package ceremony_test

// Wave-3b WebAuthn behavior proofs on isolated scratch Postgres:
// registration and discoverable authentication with a generated P-256
// key, stdlib CBOR/COSE/attestation parsing ("none" + self-attested
// "packed"), duplicate credential rejection, sign-count regression
// rejection, challenge expiry/origin checks, list/rename/revoke, and
// credential persistence.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func webauthnTestCBORHead(major byte, n uint64) []byte {
	switch {
	case n < 24:
		return []byte{major<<5 | byte(n)}
	case n < 1<<8:
		return []byte{major<<5 | 24, byte(n)}
	case n < 1<<16:
		b := make([]byte, 3)
		b[0] = major<<5 | 25
		binary.BigEndian.PutUint16(b[1:], uint16(n))
		return b
	case n < 1<<32:
		b := make([]byte, 5)
		b[0] = major<<5 | 26
		binary.BigEndian.PutUint32(b[1:], uint32(n))
		return b
	default:
		b := make([]byte, 9)
		b[0] = major<<5 | 27
		binary.BigEndian.PutUint64(b[1:], n)
		return b
	}
}

func webauthnTestCBOREncode(v any) []byte {
	switch x := v.(type) {
	case int:
		return webauthnTestCBOREncode(int64(x))
	case uint32:
		return append(webauthnTestCBORHead(0, uint64(x)), nil...)
	case int64:
		if x >= 0 {
			return webauthnTestCBORHead(0, uint64(x))
		}
		return webauthnTestCBORHead(1, uint64(-1-x))
	case string:
		return append(webauthnTestCBORHead(3, uint64(len(x))), []byte(x)...)
	case []byte:
		return append(webauthnTestCBORHead(2, uint64(len(x))), x...)
	case []any:
		out := append(webauthnTestCBORHead(4, uint64(len(x))), nil...)
		for _, item := range x {
			out = append(out, webauthnTestCBOREncode(item)...)
		}
		return out
	case map[string]any:
		converted := make(map[any]any, len(x))
		for k, v := range x {
			converted[k] = v
		}
		return webauthnTestCBOREncode(converted)
	case map[any]any:
		out := append(webauthnTestCBORHead(5, uint64(len(x))), nil...)
		for k, v := range x {
			out = append(out, webauthnTestCBOREncode(k)...)
			out = append(out, webauthnTestCBOREncode(v)...)
		}
		return out
	case bool:
		if x {
			return []byte{0xf5}
		}
		return []byte{0xf4}
	case nil:
		return []byte{0xf6}
	default:
		panic("unsupported test CBOR value")
	}
}

func webauthnTestCOSEKeyP256(t *testing.T, priv *ecdsa.PrivateKey) []byte {
	t.Helper()
	xb := make([]byte, 32)
	yb := make([]byte, 32)
	priv.PublicKey.X.FillBytes(xb)
	priv.PublicKey.Y.FillBytes(yb)
	return webauthnTestCBOREncode(map[any]any{
		int64(1): int64(2), int64(3): int64(-7),
		int64(-1): int64(1), int64(-2): xb, int64(-3): yb,
	})
}

func webauthnTestRegistrationAuthData(rpID string, flags byte, signCount uint32, aaguid [16]byte, credID, cose []byte) []byte {
	rpHash := sha256.Sum256([]byte(rpID))
	out := make([]byte, 0, 37+16+2+len(credID)+len(cose))
	out = append(out, rpHash[:]...)
	out = append(out, flags)
	var sc [4]byte
	binary.BigEndian.PutUint32(sc[:], signCount)
	out = append(out, sc[:]...)
	out = append(out, aaguid[:]...)
	var cl [2]byte
	binary.BigEndian.PutUint16(cl[:], uint16(len(credID)))
	out = append(out, cl[:]...)
	out = append(out, credID...)
	out = append(out, cose...)
	return out
}

func webauthnTestAssertionAuthData(rpID string, flags byte, signCount uint32) []byte {
	rpHash := sha256.Sum256([]byte(rpID))
	out := make([]byte, 0, 37)
	out = append(out, rpHash[:]...)
	out = append(out, flags)
	var sc [4]byte
	binary.BigEndian.PutUint32(sc[:], signCount)
	out = append(out, sc[:]...)
	return out
}

func webauthnTestRegistrationResponse(t *testing.T, priv *ecdsa.PrivateKey, credID []byte, challenge, rpID, origin, format string, signCount uint32) ceremony.WebAuthnRegistrationResponse {
	t.Helper()
	cose := webauthnTestCOSEKeyP256(t, priv)
	var aaguid [16]byte
	copy(aaguid[:], []byte("test-aaguid-1234"))
	authData := webauthnTestRegistrationAuthData(rpID, 0x45 /* UP|UV|AT */, signCount, aaguid, credID, cose)
	clientData, err := json.Marshal(map[string]any{
		"type": "webauthn.create", "challenge": challenge, "origin": origin, "crossOrigin": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	clientHash := sha256.Sum256(clientData)
	attStmt := map[any]any{}
	if format == "packed" {
		signed := make([]byte, 0, len(authData)+len(clientHash))
		signed = append(signed, authData...)
		signed = append(signed, clientHash[:]...)
		digest := sha256.Sum256(signed)
		sig, err := ecdsa.SignASN1(rand.Reader, priv, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		attStmt = map[any]any{"alg": int64(-7), "sig": sig}
	}
	attObj := webauthnTestCBOREncode(map[any]any{
		"fmt": format, "attStmt": attStmt, "authData": authData,
	})
	encodedID := base64.RawURLEncoding.EncodeToString(credID)
	return ceremony.WebAuthnRegistrationResponse{
		ID: encodedID, RawID: encodedID, Type: "public-key",
		Response: ceremony.WebAuthnRegistrationResponseInner{
			ClientDataJSON:    base64.RawURLEncoding.EncodeToString(clientData),
			AttestationObject: base64.RawURLEncoding.EncodeToString(attObj),
			Transports:        []string{"internal", "hybrid"},
		},
	}
}

func webauthnTestAssertionResponse(t *testing.T, priv *ecdsa.PrivateKey, credID []byte, challenge, rpID, origin string, signCount uint32, userHandle []byte) ceremony.WebAuthnAssertionResponse {
	t.Helper()
	authData := webauthnTestAssertionAuthData(rpID, 0x05 /* UP|UV */, signCount)
	clientData, err := json.Marshal(map[string]any{
		"type": "webauthn.get", "challenge": challenge, "origin": origin, "crossOrigin": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	clientHash := sha256.Sum256(clientData)
	signed := make([]byte, 0, len(authData)+len(clientHash))
	signed = append(signed, authData...)
	signed = append(signed, clientHash[:]...)
	digest := sha256.Sum256(signed)
	sig, err := ecdsa.SignASN1(rand.Reader, priv, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	encodedID := base64.RawURLEncoding.EncodeToString(credID)
	resp := ceremony.WebAuthnAssertionResponse{
		ID: encodedID, RawID: encodedID, Type: "public-key",
		Response: ceremony.WebAuthnAssertionResponseInner{
			ClientDataJSON:    base64.RawURLEncoding.EncodeToString(clientData),
			AuthenticatorData: base64.RawURLEncoding.EncodeToString(authData),
			Signature:         base64.RawURLEncoding.EncodeToString(sig),
		},
	}
	if len(userHandle) > 0 {
		resp.Response.UserHandle = base64.RawURLEncoding.EncodeToString(userHandle)
	}
	return resp
}

func webauthnTestCreationOpts(t *testing.T, opts ceremony.WebAuthnOptions) ceremony.WebAuthnPublicKeyCredentialCreationOptions {
	t.Helper()
	creation, ok := opts.PublicKey.(ceremony.WebAuthnPublicKeyCredentialCreationOptions)
	if !ok {
		t.Fatalf("unexpected creation options type %T", opts.PublicKey)
	}
	return creation
}

func webauthnTestRequestOpts(t *testing.T, opts ceremony.WebAuthnOptions) ceremony.WebAuthnPublicKeyCredentialRequestOptions {
	t.Helper()
	request, ok := opts.PublicKey.(ceremony.WebAuthnPublicKeyCredentialRequestOptions)
	if !ok {
		t.Fatalf("unexpected request options type %T", opts.PublicKey)
	}
	return request
}

func TestWebAuthnP256RegisterAuthenticateAndSignCount(t *testing.T) {
	ctx, pool, st := mfaWave3Setup(t)
	cfg := mfaTestConfig()
	wcfg := ceremony.WebAuthnConfig{
		RPID: "auth.irovee.test", RPDisplayName: "Irovee",
		RPOrigins: []string{"https://auth.irovee.test"},
	}
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	binding := strings.Repeat("b", 32)
	clientID := "customer-web"

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	credID := make([]byte, 32)
	if _, err := rand.Read(credID); err != nil {
		t.Fatal(err)
	}

	// --- registration ("none" attestation) ---
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	opts, err := ceremony.BeginWebAuthnRegistration(ctx, st, tx, cfg, wcfg, cOrg, cAcct, binding, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("begin registration: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	creation := webauthnTestCreationOpts(t, opts)
	if creation.RP.ID != wcfg.RPID || creation.RP.Name != wcfg.RPDisplayName || creation.Challenge == "" {
		t.Fatalf("creation options wrong: %+v", creation)
	}
	if creation.AuthenticatorSelection.ResidentKey != "required" || creation.AuthenticatorSelection.UserVerification != "required" {
		t.Fatalf("authenticator selection wrong: %+v", creation.AuthenticatorSelection)
	}
	if len(creation.ExcludeCredentials) != 0 {
		t.Fatalf("fresh user must have no excluded credentials: %+v", creation.ExcludeCredentials)
	}

	regResp := webauthnTestRegistrationResponse(t, priv, credID, creation.Challenge, wcfg.RPID, wcfg.RPOrigins[0], "none", 0)
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := ceremony.FinishWebAuthnRegistration(ctx, st, tx2, cfg, wcfg, ceremony.WebAuthnRegisterFinishParams{
		TenantID: cOrg, UserID: cAcct, ChallengeID: opts.ChallengeID,
		Binding: binding, Nickname: "primary", Response: regResp,
	}, now)
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("finish registration: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if summary.ID == "" || summary.Status != "active" || summary.Nickname != "primary" {
		t.Fatalf("registration summary wrong: %+v", summary)
	}
	var dbStatus, credHash, material, profileVersion string
	if err := pool.QueryRow(ctx, `SELECT status, credential_id_hash, encrypted_material, profile_version
		FROM auth.authenticators WHERE id = $1::uuid`, summary.ID).Scan(&dbStatus, &credHash, &material, &profileVersion); err != nil {
		t.Fatal(err)
	}
	wantHash := sha256.Sum256(credID)
	if dbStatus != "active" || credHash != hex.EncodeToString(wantHash[:]) || !strings.HasPrefix(material, "sv1.") || profileVersion != "webauthn-v1" {
		t.Fatalf("persisted credential wrong: status=%q hash=%q mat=%q profile=%q", dbStatus, credHash, material, profileVersion)
	}
	if strings.Contains(material, base64.RawURLEncoding.EncodeToString(credID)) {
		t.Fatal("credential id material must be sealed, not plaintext")
	}

	// --- duplicate credential rejection ---
	dupOpts, err := func() (ceremony.WebAuthnOptions, error) {
		tx3, err := pool.Begin(ctx)
		if err != nil {
			return ceremony.WebAuthnOptions{}, err
		}
		defer tx3.Rollback(ctx)
		o, err := ceremony.BeginWebAuthnRegistration(ctx, st, tx3, cfg, wcfg, cOrg, cAcct, binding, now)
		if err != nil {
			return o, err
		}
		return o, tx3.Commit(ctx)
	}()
	if err != nil {
		t.Fatalf("begin duplicate registration: %v", err)
	}
	dupCreation := webauthnTestCreationOpts(t, dupOpts)
	if len(dupCreation.ExcludeCredentials) != 1 {
		t.Fatalf("existing passkey must be excluded, got %+v", dupCreation.ExcludeCredentials)
	}
	dupResp := webauthnTestRegistrationResponse(t, priv, credID, dupCreation.Challenge, wcfg.RPID, wcfg.RPOrigins[0], "none", 0)
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.FinishWebAuthnRegistration(ctx, st, tx4, cfg, wcfg, ceremony.WebAuthnRegisterFinishParams{
		TenantID: cOrg, UserID: cAcct, ChallengeID: dupOpts.ChallengeID,
		Binding: binding, Nickname: "dup", Response: dupResp,
	}, now)
	if !errors.Is(err, ceremony.ErrPasskeyCredentialDuplicate) {
		tx4.Rollback(ctx)
		t.Fatalf("duplicate credential must be rejected, got %v", err)
	}
	_ = tx4.Commit(ctx)

	// --- packed self attestation happy path (second credential) ---
	priv2, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	credID2 := make([]byte, 32)
	if _, err := rand.Read(credID2); err != nil {
		t.Fatal(err)
	}
	packedOpts, err := func() (ceremony.WebAuthnOptions, error) {
		tx5, err := pool.Begin(ctx)
		if err != nil {
			return ceremony.WebAuthnOptions{}, err
		}
		defer tx5.Rollback(ctx)
		o, err := ceremony.BeginWebAuthnRegistration(ctx, st, tx5, cfg, wcfg, cOrg, cAcct, binding, now)
		if err != nil {
			return o, err
		}
		return o, tx5.Commit(ctx)
	}()
	if err != nil {
		t.Fatalf("begin packed registration: %v", err)
	}
	packedCreation := webauthnTestCreationOpts(t, packedOpts)
	packedResp := webauthnTestRegistrationResponse(t, priv2, credID2, packedCreation.Challenge, wcfg.RPID, wcfg.RPOrigins[0], "packed", 0)
	tx6, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	summary2, err := ceremony.FinishWebAuthnRegistration(ctx, st, tx6, cfg, wcfg, ceremony.WebAuthnRegisterFinishParams{
		TenantID: cOrg, UserID: cAcct, ChallengeID: packedOpts.ChallengeID,
		Binding: binding, Nickname: "backup", Response: packedResp,
	}, now)
	if err != nil {
		tx6.Rollback(ctx)
		t.Fatalf("packed self attestation must verify: %v", err)
	}
	if err := tx6.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// --- unsupported attestation format rejected ---
	tpmOpts, err := func() (ceremony.WebAuthnOptions, error) {
		tx7, err := pool.Begin(ctx)
		if err != nil {
			return ceremony.WebAuthnOptions{}, err
		}
		defer tx7.Rollback(ctx)
		o, err := ceremony.BeginWebAuthnRegistration(ctx, st, tx7, cfg, wcfg, cOrg, cAcct, binding, now)
		if err != nil {
			return o, err
		}
		return o, tx7.Commit(ctx)
	}()
	if err != nil {
		t.Fatal(err)
	}
	tpmCreation := webauthnTestCreationOpts(t, tpmOpts)
	credID3 := make([]byte, 32)
	if _, err := rand.Read(credID3); err != nil {
		t.Fatal(err)
	}
	tpmResp := webauthnTestRegistrationResponse(t, priv, credID3, tpmCreation.Challenge, wcfg.RPID, wcfg.RPOrigins[0], "tpm", 0)
	tx8, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.FinishWebAuthnRegistration(ctx, st, tx8, cfg, wcfg, ceremony.WebAuthnRegisterFinishParams{
		TenantID: cOrg, UserID: cAcct, ChallengeID: tpmOpts.ChallengeID,
		Binding: binding, Nickname: "tpm", Response: tpmResp,
	}, now)
	tx8.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrPasskeyAttestationUnsupported) {
		t.Fatalf("tpm attestation must fail unsupported, got %v", err)
	}

	// --- expired challenge rejected ---
	expOpts, err := func() (ceremony.WebAuthnOptions, error) {
		tx9, err := pool.Begin(ctx)
		if err != nil {
			return ceremony.WebAuthnOptions{}, err
		}
		defer tx9.Rollback(ctx)
		o, err := ceremony.BeginWebAuthnRegistration(ctx, st, tx9, cfg, wcfg, cOrg, cAcct, binding, now)
		if err != nil {
			return o, err
		}
		return o, tx9.Commit(ctx)
	}()
	if err != nil {
		t.Fatal(err)
	}
	expCreation := webauthnTestCreationOpts(t, expOpts)
	expResp := webauthnTestRegistrationResponse(t, priv, credID3, expCreation.Challenge, wcfg.RPID, wcfg.RPOrigins[0], "none", 0)
	tx10, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.FinishWebAuthnRegistration(ctx, st, tx10, cfg, wcfg, ceremony.WebAuthnRegisterFinishParams{
		TenantID: cOrg, UserID: cAcct, ChallengeID: expOpts.ChallengeID,
		Binding: binding, Nickname: "expired", Response: expResp,
	}, now.Add(10*time.Minute))
	tx10.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrPasskeyChallengeInvalid) {
		t.Fatalf("expired challenge must be invalid, got %v", err)
	}

	// --- authentication happy path (sign count 0 -> 5) ---
	beginAuth := func(at time.Time) (ceremony.WebAuthnOptions, ceremony.WebAuthnPublicKeyCredentialRequestOptions) {
		t.Helper()
		tx11, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx11.Rollback(ctx)
		o, err := ceremony.BeginWebAuthnAuthentication(ctx, st, tx11, cfg, wcfg, cOrg, binding, clientID, at)
		if err != nil {
			t.Fatalf("begin auth: %v", err)
		}
		if err := tx11.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		return o, webauthnTestRequestOpts(t, o)
	}
	authOpts, authReq := beginAuth(now)
	if authReq.RPID != wcfg.RPID || authReq.Challenge == "" || authReq.UserVerification != "required" || len(authReq.AllowCredentials) != 0 {
		t.Fatalf("authentication request options wrong: %+v", authReq)
	}
	authResp := webauthnTestAssertionResponse(t, priv, credID, authReq.Challenge, wcfg.RPID, wcfg.RPOrigins[0], 5, []byte(cAcct))
	tx12, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	authenticated, err := ceremony.FinishWebAuthnAuthentication(ctx, st, tx12, cfg, wcfg, ceremony.WebAuthnAuthenticateParams{
		TenantID: cOrg, ChallengeID: authOpts.ChallengeID, Binding: binding,
		ClientID: clientID, Response: authResp,
	}, now)
	if err != nil {
		tx12.Rollback(ctx)
		t.Fatalf("finish authentication: %v", err)
	}
	if err := tx12.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if authenticated.TenantID != cOrg || authenticated.UserID != cAcct {
		t.Fatalf("authenticated principal wrong: %+v", authenticated)
	}

	// --- sign-count regression (5 -> 4) rejected ---
	regOpts, regReq := beginAuth(now)
	clonedResp := webauthnTestAssertionResponse(t, priv, credID, regReq.Challenge, wcfg.RPID, wcfg.RPOrigins[0], 4, []byte(cAcct))
	tx13, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.FinishWebAuthnAuthentication(ctx, st, tx13, cfg, wcfg, ceremony.WebAuthnAuthenticateParams{
		TenantID: cOrg, ChallengeID: regOpts.ChallengeID, Binding: binding,
		ClientID: clientID, Response: clonedResp,
	}, now)
	if !errors.Is(err, ceremony.ErrPasskeyClonedAuthenticator) {
		tx13.Rollback(ctx)
		t.Fatalf("sign-count regression must be rejected, got %v", err)
	}
	_ = tx13.Commit(ctx)

	// Same count (5 -> 5) also rejected as cloned/replayed.
	replayOpts, replayReq := beginAuth(now)
	replayResp := webauthnTestAssertionResponse(t, priv, credID, replayReq.Challenge, wcfg.RPID, wcfg.RPOrigins[0], 5, []byte(cAcct))
	tx14, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.FinishWebAuthnAuthentication(ctx, st, tx14, cfg, wcfg, ceremony.WebAuthnAuthenticateParams{
		TenantID: cOrg, ChallengeID: replayOpts.ChallengeID, Binding: binding,
		ClientID: clientID, Response: replayResp,
	}, now)
	if !errors.Is(err, ceremony.ErrPasskeyClonedAuthenticator) {
		tx14.Rollback(ctx)
		t.Fatalf("non-increasing sign count must be rejected, got %v", err)
	}
	_ = tx14.Commit(ctx)

	// Counter advance 5 -> 6 accepted.
	nextOpts, nextReq := beginAuth(now)
	nextResp := webauthnTestAssertionResponse(t, priv, credID, nextReq.Challenge, wcfg.RPID, wcfg.RPOrigins[0], 6, []byte(cAcct))
	tx15, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ceremony.FinishWebAuthnAuthentication(ctx, st, tx15, cfg, wcfg, ceremony.WebAuthnAuthenticateParams{
		TenantID: cOrg, ChallengeID: nextOpts.ChallengeID, Binding: binding,
		ClientID: clientID, Response: nextResp,
	}, now); err != nil {
		tx15.Rollback(ctx)
		t.Fatalf("counter advance must succeed: %v", err)
	}
	if err := tx15.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// --- wrong origin rejected ---
	badOriginOpts, badOriginReq := beginAuth(now)
	badOriginResp := webauthnTestAssertionResponse(t, priv, credID, badOriginReq.Challenge, wcfg.RPID, "https://evil.example", 7, []byte(cAcct))
	tx16, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.FinishWebAuthnAuthentication(ctx, st, tx16, cfg, wcfg, ceremony.WebAuthnAuthenticateParams{
		TenantID: cOrg, ChallengeID: badOriginOpts.ChallengeID, Binding: binding,
		ClientID: clientID, Response: badOriginResp,
	}, now)
	tx16.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrPasskeyInvalidResponse) {
		t.Fatalf("wrong origin must be rejected, got %v", err)
	}

	// --- list + rename lifecycle ---
	listed, err := ceremony.ListWebAuthnCredentials(ctx, st, pool, cfg, cOrg, cAcct, now)
	if err != nil {
		t.Fatalf("list credentials: %v", err)
	}
	if len(listed) != 2 {
		t.Fatalf("expected 2 credentials, got %d", len(listed))
	}
	tx17, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := ceremony.RenameWebAuthnCredential(ctx, st, tx17, cfg, cOrg, cAcct, summary.ID, "laptop", now)
	if err != nil {
		tx17.Rollback(ctx)
		t.Fatalf("rename credential: %v", err)
	}
	if err := tx17.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if renamed.Nickname != "laptop" {
		t.Fatalf("rename projection wrong: %+v", renamed)
	}

	// --- revoked credential cannot authenticate ---
	tx18, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.RevokeWebAuthnCredential(ctx, st, tx18, cfg, cOrg, cAcct, summary2.ID, now); err != nil {
		tx18.Rollback(ctx)
		t.Fatalf("revoke second credential: %v", err)
	}
	if err := tx18.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	revOpts, revReq := beginAuth(now)
	revResp := webauthnTestAssertionResponse(t, priv2, credID2, revReq.Challenge, wcfg.RPID, wcfg.RPOrigins[0], 1, []byte(cAcct))
	tx19, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.FinishWebAuthnAuthentication(ctx, st, tx19, cfg, wcfg, ceremony.WebAuthnAuthenticateParams{
		TenantID: cOrg, ChallengeID: revOpts.ChallengeID, Binding: binding,
		ClientID: clientID, Response: revResp,
	}, now)
	tx19.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrPasskeyCredentialMissing) {
		t.Fatalf("revoked credential must not authenticate, got %v", err)
	}
}
