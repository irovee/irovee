package ceremony

// Wave-3b WebAuthn/passkey ceremonies implemented with stdlib crypto:
// registration (challenge + attestationObject/CBOR/authData parsing,
// "none" and self-attested "packed" attestation verification, COSE
// P-256/RSA/Ed25519 keys, duplicate credential rejection) and
// discoverable authentication (challenge binding, clientData/origin
// checks, assertion signature over authenticatorData||clientDataHash,
// sign-count monotonicity / cloned-authenticator detection, counter
// update). Challenges persist sealed in auth.authentication_challenges;
// credentials persist sealed in auth.authenticators (type passkey).
//
// Tenant authority always comes from the caller (token context); every
// ceremony resolves tenant memberships and active accounts fail-closed.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

const (
	webauthnDefaultTTL       = 5 * time.Minute
	webauthnDefaultTimeoutMs = 60000
	webauthnMaxAttempts      = 5
	webauthnMaxCredentialID  = 1023
	webauthnMaxNicknameLen   = 120
	webauthnProfileVersion   = "webauthn-v1"
)

var (
	ErrPasskeyChallengeInvalid       = errors.New("ceremony: passkey challenge invalid")
	ErrPasskeyChallengeExpired       = errors.New("ceremony: passkey challenge expired")
	ErrPasskeyCredentialMissing      = errors.New("ceremony: passkey credential missing")
	ErrPasskeyCredentialDuplicate    = errors.New("ceremony: passkey credential already registered")
	ErrPasskeyUserInvalid            = errors.New("ceremony: passkey user not eligible")
	ErrPasskeyVerificationFailed     = errors.New("ceremony: passkey verification failed")
	ErrPasskeyClonedAuthenticator    = errors.New("ceremony: passkey sign counter regression")
	ErrPasskeyAttestationUnsupported = errors.New("ceremony: passkey attestation format unsupported")
	ErrPasskeyInvalidResponse        = errors.New("ceremony: invalid passkey response")
	ErrPasskeyBindingInvalid         = errors.New("ceremony: invalid passkey ceremony binding")
	ErrPasskeyClientRequired         = errors.New("ceremony: passkey client id required")
)

// WebAuthnConfig configures relying-party identity and exact origins.
type WebAuthnConfig struct {
	RPID          string
	RPDisplayName string
	RPOrigins     []string
	TTL           time.Duration
	TimeoutMs     int
}

func webauthnNormalizeConfig(cfg WebAuthnConfig) (WebAuthnConfig, error) {
	cfg.RPID = strings.TrimSpace(cfg.RPID)
	cfg.RPDisplayName = strings.TrimSpace(cfg.RPDisplayName)
	if cfg.RPID == "" {
		return cfg, fmt.Errorf("%w: webauthn RPID is required", ErrMisconfigured)
	}
	if cfg.RPDisplayName == "" {
		cfg.RPDisplayName = cfg.RPID
	}
	if cfg.TTL <= 0 {
		cfg.TTL = webauthnDefaultTTL
	}
	if cfg.TimeoutMs <= 0 {
		cfg.TimeoutMs = webauthnDefaultTimeoutMs
	}
	origins := make([]string, 0, len(cfg.RPOrigins))
	seen := map[string]bool{}
	for _, raw := range cfg.RPOrigins {
		origin := strings.TrimSpace(raw)
		if origin == "" || seen[origin] {
			continue
		}
		u, err := url.Parse(origin)
		if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return cfg, fmt.Errorf("%w: invalid webauthn origin %q", ErrMisconfigured, origin)
		}
		if u.Scheme != "https" && u.Scheme != "http" {
			return cfg, fmt.Errorf("%w: invalid webauthn origin scheme %q", ErrMisconfigured, origin)
		}
		if u.Path != "" && u.Path != "/" {
			return cfg, fmt.Errorf("%w: webauthn origin must not have a path %q", ErrMisconfigured, origin)
		}
		seen[origin] = true
		origins = append(origins, origin)
	}
	if len(origins) == 0 {
		return cfg, fmt.Errorf("%w: at least one exact webauthn origin is required", ErrMisconfigured)
	}
	cfg.RPOrigins = origins
	return cfg, nil
}

// WebAuthnCredentialFlags captures authenticator data flags.
type WebAuthnCredentialFlags struct {
	UserPresent    bool `json:"user_present"`
	UserVerified   bool `json:"user_verified"`
	BackupEligible bool `json:"backup_eligible"`
	BackupState    bool `json:"backup_state"`
}

// WebAuthnCredential is the persisted passkey credential state.
type WebAuthnCredential struct {
	ID                []byte                  `json:"id"`
	PublicKeyCOSE     []byte                  `json:"public_key_cose"`
	SignCount         uint32                  `json:"sign_count"`
	AAGUID            string                  `json:"aaguid"`
	Transports        []string                `json:"transports,omitempty"`
	Flags             WebAuthnCredentialFlags `json:"flags"`
	AttestationFormat string                  `json:"attestation_format,omitempty"`
}

type mfaPasskeyMaterial struct {
	Credential WebAuthnCredential `json:"credential"`
	Nickname   string             `json:"nickname,omitempty"`
	UserHandle []byte             `json:"user_handle"`
}

func mfaOpenPasskeyMaterial(encrypted, secret string) (mfaPasskeyMaterial, error) {
	plain, err := mfaOpenValue(encrypted, secret)
	if err != nil {
		return mfaPasskeyMaterial{}, err
	}
	var material mfaPasskeyMaterial
	if err := json.Unmarshal([]byte(plain), &material); err != nil {
		return mfaPasskeyMaterial{}, fmt.Errorf("ceremony: decode passkey material: %w", err)
	}
	if len(material.Credential.ID) == 0 || len(material.Credential.PublicKeyCOSE) == 0 {
		return mfaPasskeyMaterial{}, errors.New("ceremony: incomplete passkey material")
	}
	return material, nil
}

func mfaSealPasskeyMaterial(material mfaPasskeyMaterial, secret string) (string, error) {
	raw, err := json.Marshal(material)
	if err != nil {
		return "", err
	}
	return mfaSealValue(string(raw), secret)
}

type webauthnChallengeSession struct {
	Challenge     string    `json:"challenge"`
	RPID          string    `json:"rp_id"`
	Origins       []string  `json:"origins"`
	UserID        string    `json:"user_id,omitempty"`
	UserHandle    []byte    `json:"user_handle,omitempty"`
	Purpose       string    `json:"purpose"`
	BindingDigest string    `json:"binding_digest"`
	Origin        string    `json:"origin"`
	ExpiresAt     time.Time `json:"expires_at"`
}

// WebAuthnOptions is returned by registration/authentication begin.
type WebAuthnOptions struct {
	ChallengeID string    `json:"challenge_id"`
	PublicKey   any       `json:"public_key"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// WebAuthnCredentialParameter is a pubKeyCredParams entry.
type WebAuthnCredentialParameter struct {
	Type string `json:"type"`
	Alg  int    `json:"alg"`
}

// WebAuthnCredentialDescriptor is an exclude/allow credential entry.
type WebAuthnCredentialDescriptor struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Transports []string `json:"transports,omitempty"`
}

// WebAuthnRelyingPartyEntity describes the RP.
type WebAuthnRelyingPartyEntity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// WebAuthnUserEntity describes the user handle payload.
type WebAuthnUserEntity struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
}

// WebAuthnAuthenticatorSelection carries authenticator constraints.
type WebAuthnAuthenticatorSelection struct {
	AuthenticatorAttachment string `json:"authenticatorAttachment,omitempty"`
	ResidentKey             string `json:"residentKey"`
	RequireResidentKey      bool   `json:"requireResidentKey"`
	UserVerification        string `json:"userVerification"`
}

// WebAuthnPublicKeyCredentialCreationOptions is the navigator
// credentials.create publicKey payload.
type WebAuthnPublicKeyCredentialCreationOptions struct {
	Challenge              string                         `json:"challenge"`
	RP                     WebAuthnRelyingPartyEntity     `json:"rp"`
	User                   WebAuthnUserEntity             `json:"user"`
	PubKeyCredParams       []WebAuthnCredentialParameter  `json:"pubKeyCredParams"`
	Timeout                int                            `json:"timeout"`
	Attestation            string                         `json:"attestation"`
	AuthenticatorSelection WebAuthnAuthenticatorSelection `json:"authenticatorSelection"`
	ExcludeCredentials     []WebAuthnCredentialDescriptor `json:"excludeCredentials,omitempty"`
}

// WebAuthnPublicKeyCredentialRequestOptions is the navigator
// credentials.get publicKey payload.
type WebAuthnPublicKeyCredentialRequestOptions struct {
	Challenge        string                         `json:"challenge"`
	Timeout          int                            `json:"timeout"`
	RPID             string                         `json:"rpId"`
	AllowCredentials []WebAuthnCredentialDescriptor `json:"allowCredentials"`
	UserVerification string                         `json:"userVerification"`
}

// WebAuthnCredentialSummary is the safe passkey projection.
type WebAuthnCredentialSummary struct {
	ID             string     `json:"id"`
	Nickname       string     `json:"nickname,omitempty"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
	BackupEligible bool       `json:"backup_eligible"`
	BackupState    bool       `json:"backup_state"`
	Transports     []string   `json:"transports,omitempty"`
}

// WebAuthnAuthentication is returned by a successful assertion.
type WebAuthnAuthentication struct {
	TenantID string `json:"tenant_id"`
	UserID   string `json:"user_id"`
}

// WebAuthnRegistrationResponse is the parsed browser registration JSON.
type WebAuthnRegistrationResponse struct {
	ID                     string                            `json:"id"`
	RawID                  string                            `json:"rawId"`
	Type                   string                            `json:"type"`
	Response               WebAuthnRegistrationResponseInner `json:"response"`
	ClientExtensionResults map[string]any                    `json:"clientExtensionResults,omitempty"`
}

// WebAuthnRegistrationResponseInner carries registration authenticator
// response fields.
type WebAuthnRegistrationResponseInner struct {
	ClientDataJSON    string   `json:"clientDataJSON"`
	AttestationObject string   `json:"attestationObject"`
	Transports        []string `json:"transports,omitempty"`
}

// WebAuthnAssertionResponse is the parsed browser assertion JSON.
type WebAuthnAssertionResponse struct {
	ID       string                         `json:"id"`
	RawID    string                         `json:"rawId"`
	Type     string                         `json:"type"`
	Response WebAuthnAssertionResponseInner `json:"response"`
}

// WebAuthnAssertionResponseInner carries assertion response fields.
type WebAuthnAssertionResponseInner struct {
	ClientDataJSON    string `json:"clientDataJSON"`
	AuthenticatorData string `json:"authenticatorData"`
	Signature         string `json:"signature"`
	UserHandle        string `json:"userHandle,omitempty"`
}

// WebAuthnRegisterFinishParams carries token-context identity and the
// browser registration response.
type WebAuthnRegisterFinishParams struct {
	TenantID    string
	UserID      string
	ChallengeID string
	Binding     string
	Nickname    string
	Response    WebAuthnRegistrationResponse
	EmailHash   string
	IPAddress   string
}

// WebAuthnAuthenticateParams carries token-context identity and the
// browser assertion response.
type WebAuthnAuthenticateParams struct {
	TenantID    string
	ChallengeID string
	Binding     string
	ClientID    string
	Response    WebAuthnAssertionResponse
	EmailHash   string
	IPAddress   string
}

func webauthnHashBinding(value string) string { return mfaHashHex(value) }
func webauthnAuthBinding(binding, client string) string {
	return mfaHashHex(binding + "\x00" + strings.TrimSpace(client))
}

func webauthnValidateBinding(value string) error {
	value = strings.TrimSpace(value)
	if len(value) < 32 || len(value) > 256 {
		return fmt.Errorf("%w: X-WebAuthn-Binding must contain 32 to 256 characters", ErrPasskeyBindingInvalid)
	}
	return nil
}

func webauthnCredentialIDHash(id []byte) string {
	sum := sha256.Sum256(id)
	return hex.EncodeToString(sum[:])
}

func webauthnDecodeResponseID(id, rawID string) ([]byte, error) {
	if strings.TrimSpace(rawID) == "" {
		return nil, fmt.Errorf("%w: missing rawId", ErrPasskeyInvalidResponse)
	}
	raw, err := webauthnDecodeBase64URL(rawID)
	if err != nil {
		return nil, fmt.Errorf("%w: rawId: %v", ErrPasskeyInvalidResponse, err)
	}
	if len(raw) == 0 || len(raw) > webauthnMaxCredentialID {
		return nil, fmt.Errorf("%w: invalid credential id length", ErrPasskeyInvalidResponse)
	}
	if strings.TrimSpace(id) != "" {
		decodedID, err := webauthnDecodeBase64URL(id)
		if err != nil {
			return nil, fmt.Errorf("%w: id: %v", ErrPasskeyInvalidResponse, err)
		}
		if !hmac.Equal(decodedID, raw) {
			return nil, fmt.Errorf("%w: id does not match rawId", ErrPasskeyInvalidResponse)
		}
	}
	return raw, nil
}

func webauthnCleanTransports(transports []string) []string {
	out := make([]string, 0, len(transports))
	seen := map[string]bool{}
	for _, raw := range transports {
		v := strings.TrimSpace(raw)
		if v == "" || len(v) > 32 || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
		if len(out) >= 10 {
			break
		}
	}
	return out
}

// BeginWebAuthnRegistration creates a discoverable registration
// challenge and returns the creation options.
func BeginWebAuthnRegistration(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, wcfg WebAuthnConfig, tenantID, userID, binding string, now time.Time) (WebAuthnOptions, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return WebAuthnOptions{}, ErrMisconfigured
	}
	wcfg, err := webauthnNormalizeConfig(wcfg)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	if err := webauthnValidateBinding(binding); err != nil {
		return WebAuthnOptions{}, err
	}
	tenantID = strings.TrimSpace(tenantID)
	userID = strings.TrimSpace(userID)
	if tenantID == "" || userID == "" {
		return WebAuthnOptions{}, errors.New("ceremony: tenant and user are required (from token context)")
	}
	authCtx, ok, err := st.ResolveMFAAuthContext(ctx, tx, tenantID, userID)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	if !ok {
		return WebAuthnOptions{}, ErrPasskeyUserInvalid
	}
	existing, err := st.ListMFAAuthenticators(ctx, tx, tenantID, userID, []string{"passkey"}, []string{mfaFactorActive})
	if err != nil {
		return WebAuthnOptions{}, err
	}
	exclude := make([]WebAuthnCredentialDescriptor, 0, len(existing))
	for _, row := range existing {
		material, err := mfaOpenPasskeyMaterial(row.EncryptedMaterial, cfg.TokenSecret)
		if err != nil {
			return WebAuthnOptions{}, err
		}
		exclude = append(exclude, WebAuthnCredentialDescriptor{
			ID:   base64.RawURLEncoding.EncodeToString(material.Credential.ID),
			Type: "public-key", Transports: material.Credential.Transports,
		})
	}
	challengeID, err := newV7(now)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	challenge, err := rawToken()
	if err != nil {
		return WebAuthnOptions{}, err
	}
	expiresAt := now.Add(wcfg.TTL)
	session := webauthnChallengeSession{
		Challenge: challenge, RPID: wcfg.RPID, Origins: wcfg.RPOrigins,
		UserID: userID, UserHandle: []byte(userID), Purpose: "registration",
		BindingDigest: webauthnHashBinding(strings.TrimSpace(binding)),
		Origin:        wcfg.RPOrigins[0], ExpiresAt: expiresAt,
	}
	rawSession, err := json.Marshal(session)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	sealed, err := mfaSealValue(string(rawSession), cfg.TokenSecret)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	if err := st.CreatePasskeyChallenge(ctx, tx, challengeID, authCtx.RealmID, authCtx.ApplicationID,
		userID, "registration", mfaHashHex(challenge), session.BindingDigest, sealed, userID, expiresAt, now); err != nil {
		return WebAuthnOptions{}, err
	}
	opts := WebAuthnPublicKeyCredentialCreationOptions{
		Challenge: challenge,
		RP:        WebAuthnRelyingPartyEntity{ID: wcfg.RPID, Name: wcfg.RPDisplayName},
		User:      WebAuthnUserEntity{ID: base64.RawURLEncoding.EncodeToString([]byte(userID)), Name: userID, DisplayName: userID},
		PubKeyCredParams: []WebAuthnCredentialParameter{
			{Type: "public-key", Alg: int(webauthnCOSEAlgES256)},
			{Type: "public-key", Alg: int(webauthnCOSEAlgRS256)},
			{Type: "public-key", Alg: int(webauthnCOSEAlgEdDSA)},
		},
		Timeout:     wcfg.TimeoutMs,
		Attestation: "none",
		AuthenticatorSelection: WebAuthnAuthenticatorSelection{
			ResidentKey: "required", RequireResidentKey: true, UserVerification: "required",
		},
		ExcludeCredentials: exclude,
	}
	return WebAuthnOptions{ChallengeID: challengeID, PublicKey: opts, ExpiresAt: expiresAt}, nil
}

// BeginWebAuthnAuthentication creates a discoverable login challenge.
func BeginWebAuthnAuthentication(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, wcfg WebAuthnConfig, tenantID, binding, clientID string, now time.Time) (WebAuthnOptions, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return WebAuthnOptions{}, ErrMisconfigured
	}
	wcfg, err := webauthnNormalizeConfig(wcfg)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	if err := webauthnValidateBinding(binding); err != nil {
		return WebAuthnOptions{}, err
	}
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return WebAuthnOptions{}, ErrPasskeyClientRequired
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return WebAuthnOptions{}, errors.New("ceremony: tenant is required (from token context)")
	}
	authCtx, ok, err := st.ResolveTenantApplicationContext(ctx, tx, tenantID)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	if !ok {
		return WebAuthnOptions{}, ErrPasskeyUserInvalid
	}
	challengeID, err := newV7(now)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	challenge, err := rawToken()
	if err != nil {
		return WebAuthnOptions{}, err
	}
	expiresAt := now.Add(wcfg.TTL)
	session := webauthnChallengeSession{
		Challenge: challenge, RPID: wcfg.RPID, Origins: wcfg.RPOrigins,
		Purpose: "authentication", BindingDigest: webauthnAuthBinding(binding, clientID),
		Origin: wcfg.RPOrigins[0], ExpiresAt: expiresAt,
	}
	rawSession, err := json.Marshal(session)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	sealed, err := mfaSealValue(string(rawSession), cfg.TokenSecret)
	if err != nil {
		return WebAuthnOptions{}, err
	}
	if err := st.CreatePasskeyChallenge(ctx, tx, challengeID, authCtx.RealmID, authCtx.ApplicationID,
		"", "authentication", mfaHashHex(challenge), session.BindingDigest, sealed, "", expiresAt, now); err != nil {
		return WebAuthnOptions{}, err
	}
	opts := WebAuthnPublicKeyCredentialRequestOptions{
		Challenge: challenge, Timeout: wcfg.TimeoutMs, RPID: wcfg.RPID,
		AllowCredentials: []WebAuthnCredentialDescriptor{},
		UserVerification: "required",
	}
	return WebAuthnOptions{ChallengeID: challengeID, PublicKey: opts, ExpiresAt: expiresAt}, nil
}

func webauthnConsumeChallenge(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, wcfg WebAuthnConfig, tenantID, id, purpose, expectedBindingDigest string, now time.Time) (*webauthnChallengeSession, error) {
	id = strings.TrimSpace(id)
	tenantID = strings.TrimSpace(tenantID)
	if id == "" || tenantID == "" {
		return nil, ErrPasskeyChallengeInvalid
	}
	row, found, err := st.LoadPasskeyChallengeForUpdate(ctx, tx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrPasskeyChallengeInvalid
	}
	if row.ConsumedAt != nil || !row.ExpiresAt.After(now) || row.CeremonyKind != purpose ||
		row.AttemptCount >= webauthnMaxAttempts ||
		!hmac.Equal([]byte(row.BindingDigest), []byte(expectedBindingDigest)) {
		return nil, ErrPasskeyChallengeInvalid
	}
	consumed, err := st.MarkPasskeyChallengeConsumed(ctx, tx, row.ID, now)
	if err != nil {
		return nil, err
	}
	if consumed != 1 {
		return nil, ErrPasskeyChallengeInvalid
	}
	plain, err := mfaOpenValue(row.EncryptedMaterial, cfg.TokenSecret)
	if err != nil {
		return nil, ErrPasskeyChallengeInvalid
	}
	var session webauthnChallengeSession
	if err := json.Unmarshal([]byte(plain), &session); err != nil {
		return nil, ErrPasskeyChallengeInvalid
	}
	if session.Challenge == "" || session.RPID != wcfg.RPID || session.Purpose != purpose || session.BindingDigest != expectedBindingDigest {
		return nil, ErrPasskeyChallengeInvalid
	}
	return &session, nil
}

type webauthnCollectedClientData struct {
	Type        string `json:"type"`
	Challenge   string `json:"challenge"`
	Origin      string `json:"origin"`
	CrossOrigin bool   `json:"crossOrigin"`
}

func webauthnVerifyClientData(clientDataJSON []byte, expectedType string, session *webauthnChallengeSession, wcfg WebAuthnConfig) error {
	var data webauthnCollectedClientData
	if err := json.Unmarshal(clientDataJSON, &data); err != nil {
		return fmt.Errorf("%w: clientDataJSON: %v", ErrPasskeyInvalidResponse, err)
	}
	if data.Type != expectedType {
		return fmt.Errorf("%w: unexpected clientData type %q", ErrPasskeyInvalidResponse, data.Type)
	}
	if data.CrossOrigin {
		return fmt.Errorf("%w: cross-origin ceremony rejected", ErrPasskeyInvalidResponse)
	}
	gotChallenge, err := webauthnDecodeBase64URL(data.Challenge)
	if err != nil {
		return fmt.Errorf("%w: challenge: %v", ErrPasskeyInvalidResponse, err)
	}
	wantChallenge, err := webauthnDecodeBase64URL(session.Challenge)
	if err != nil || !hmac.Equal(gotChallenge, wantChallenge) {
		return fmt.Errorf("%w: challenge mismatch", ErrPasskeyInvalidResponse)
	}
	origin := strings.TrimSpace(data.Origin)
	if origin == "" {
		return fmt.Errorf("%w: origin required", ErrPasskeyInvalidResponse)
	}
	if !webauthnOriginAllowed(origin, session.Origins) || !webauthnOriginAllowed(origin, wcfg.RPOrigins) {
		return fmt.Errorf("%w: origin %q not allowed", ErrPasskeyInvalidResponse, origin)
	}
	return nil
}

func webauthnOriginAllowed(origin string, allowed []string) bool {
	for _, candidate := range allowed {
		if candidate == origin {
			return true
		}
	}
	return false
}

type webauthnAuthData struct {
	RPIDHash                []byte
	Flags                   byte
	SignCount               uint32
	AAGUID                  []byte
	CredentialID            []byte
	CredentialPublicKeyCOSE []byte
}

func webauthnParseAuthData(data []byte, expectAttested bool) (*webauthnAuthData, error) {
	if len(data) < 37 {
		return nil, fmt.Errorf("%w: authenticatorData too short", ErrPasskeyInvalidResponse)
	}
	out := &webauthnAuthData{
		RPIDHash:  append([]byte(nil), data[:32]...),
		Flags:     data[32],
		SignCount: binary.BigEndian.Uint32(data[33:37]),
	}
	attested := out.Flags&0x40 != 0
	if expectAttested && !attested {
		return nil, fmt.Errorf("%w: attested credential data missing", ErrPasskeyInvalidResponse)
	}
	if !expectAttested && attested {
		return nil, fmt.Errorf("%w: unexpected attested credential data", ErrPasskeyInvalidResponse)
	}
	if !attested {
		return out, nil
	}
	if len(data) < 37+16+2 {
		return nil, fmt.Errorf("%w: attested credential data truncated", ErrPasskeyInvalidResponse)
	}
	off := 37
	out.AAGUID = append([]byte(nil), data[off:off+16]...)
	off += 16
	credLen := int(binary.BigEndian.Uint16(data[off : off+2]))
	off += 2
	if credLen <= 0 || credLen > webauthnMaxCredentialID || len(data) < off+credLen {
		return nil, fmt.Errorf("%w: invalid credential id length", ErrPasskeyInvalidResponse)
	}
	out.CredentialID = append([]byte(nil), data[off:off+credLen]...)
	off += credLen
	if off >= len(data) {
		return nil, fmt.Errorf("%w: credential public key missing", ErrPasskeyInvalidResponse)
	}
	out.CredentialPublicKeyCOSE = append([]byte(nil), data[off:]...)
	return out, nil
}

func webauthnVerifyFlags(flags byte, requireUV bool) error {
	if flags&0x01 == 0 {
		return fmt.Errorf("%w: user presence flag missing", ErrPasskeyVerificationFailed)
	}
	if requireUV && flags&0x04 == 0 {
		return fmt.Errorf("%w: user verification flag missing", ErrPasskeyVerificationFailed)
	}
	return nil
}

func webauthnVerifyRPIDHash(got []byte, rpID string) error {
	want := sha256.Sum256([]byte(rpID))
	if !hmac.Equal(got, want[:]) {
		return fmt.Errorf("%w: rpIdHash mismatch", ErrPasskeyInvalidResponse)
	}
	return nil
}

func webauthnCBORInt(m map[any]any, key string) (int64, bool) {
	v, ok := webauthnCBORMapGet(m, key)
	if !ok {
		return 0, false
	}
	n, ok := v.(int64)
	return n, ok
}

// FinishWebAuthnRegistration consumes the registration challenge,
// verifies the attestation and credential proof, rejects duplicate
// credential ids, and persists the passkey authenticator.
func FinishWebAuthnRegistration(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, wcfg WebAuthnConfig, params WebAuthnRegisterFinishParams, now time.Time) (WebAuthnCredentialSummary, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return WebAuthnCredentialSummary{}, ErrMisconfigured
	}
	wcfg, err := webauthnNormalizeConfig(wcfg)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if err := webauthnValidateBinding(params.Binding); err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	params.TenantID = strings.TrimSpace(params.TenantID)
	params.UserID = strings.TrimSpace(params.UserID)
	params.ChallengeID = strings.TrimSpace(params.ChallengeID)
	nickname := strings.TrimSpace(params.Nickname)
	if len(nickname) > webauthnMaxNicknameLen {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: passkey nickname is too long", ErrPasskeyInvalidResponse)
	}
	if params.TenantID == "" || params.UserID == "" {
		return WebAuthnCredentialSummary{}, errors.New("ceremony: tenant and user are required (from token context)")
	}
	session, err := webauthnConsumeChallenge(ctx, st, tx, cfg, wcfg, params.TenantID, params.ChallengeID,
		"registration", webauthnHashBinding(strings.TrimSpace(params.Binding)), now)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if session.UserID != params.UserID {
		return WebAuthnCredentialSummary{}, ErrPasskeyChallengeInvalid
	}
	authCtx, ok, err := st.ResolveMFAAuthContext(ctx, tx, params.TenantID, params.UserID)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if !ok {
		return WebAuthnCredentialSummary{}, ErrPasskeyUserInvalid
	}
	response := params.Response
	if response.Type != "public-key" {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: credential type must be public-key", ErrPasskeyInvalidResponse)
	}
	rawID, err := webauthnDecodeResponseID(response.ID, response.RawID)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	clientDataJSON, err := webauthnDecodeBase64URL(response.Response.ClientDataJSON)
	if err != nil {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: clientDataJSON: %v", ErrPasskeyInvalidResponse, err)
	}
	if err := webauthnVerifyClientData(clientDataJSON, "webauthn.create", session, wcfg); err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	clientDataHash := sha256.Sum256(clientDataJSON)
	attestationBytes, err := webauthnDecodeBase64URL(response.Response.AttestationObject)
	if err != nil {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: attestationObject: %v", ErrPasskeyInvalidResponse, err)
	}
	decodedAtt, consumed, err := webauthnCBORDecode(attestationBytes)
	if err != nil {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: attestationObject cbor: %v", ErrPasskeyInvalidResponse, err)
	}
	if consumed != len(attestationBytes) {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: trailing attestation bytes", ErrPasskeyInvalidResponse)
	}
	attMap, ok := decodedAtt.(map[any]any)
	if !ok {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: attestationObject is not a map", ErrPasskeyInvalidResponse)
	}
	format, ok := webauthnCBORString(attMap, "fmt")
	if !ok || format == "" {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: attestation fmt missing", ErrPasskeyInvalidResponse)
	}
	authDataRaw, ok := webauthnCBORBytes(attMap, "authData")
	if !ok || len(authDataRaw) == 0 {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: attestation authData missing", ErrPasskeyInvalidResponse)
	}
	attStmtValue, hasAttStmt := webauthnCBORMapGet(attMap, "attStmt")
	attStmt, ok := attStmtValue.(map[any]any)
	if !hasAttStmt || !ok {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: attestation attStmt missing", ErrPasskeyInvalidResponse)
	}
	authData, err := webauthnParseAuthData(authDataRaw, true)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if err := webauthnVerifyRPIDHash(authData.RPIDHash, wcfg.RPID); err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if err := webauthnVerifyFlags(authData.Flags, true); err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if !hmac.Equal(authData.CredentialID, rawID) {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: credential id mismatch", ErrPasskeyInvalidResponse)
	}
	credKey, err := webauthnParseCOSECredentialKey(authData.CredentialPublicKeyCOSE)
	if err != nil {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: %v", ErrPasskeyInvalidResponse, err)
	}
	switch format {
	case "none":
		if len(attStmt) != 0 {
			return WebAuthnCredentialSummary{}, fmt.Errorf("%w: none attestation must have empty statement", ErrPasskeyInvalidResponse)
		}
	case "packed":
		if _, hasX5C := webauthnCBORMapGet(attStmt, "x5c"); hasX5C {
			return WebAuthnCredentialSummary{}, fmt.Errorf("%w: packed x5c attestation is not trusted without a trust anchor", ErrPasskeyAttestationUnsupported)
		}
		if _, hasECDAA := webauthnCBORMapGet(attStmt, "ecdaaKeyId"); hasECDAA {
			return WebAuthnCredentialSummary{}, fmt.Errorf("%w: packed ECDAA unsupported", ErrPasskeyAttestationUnsupported)
		}
		attAlg, ok := webauthnCBORInt(attStmt, "alg")
		if !ok || attAlg != credKey.alg {
			return WebAuthnCredentialSummary{}, fmt.Errorf("%w: packed alg mismatch", ErrPasskeyVerificationFailed)
		}
		sig, ok := webauthnCBORBytes(attStmt, "sig")
		if !ok || len(sig) == 0 {
			return WebAuthnCredentialSummary{}, fmt.Errorf("%w: packed signature missing", ErrPasskeyInvalidResponse)
		}
		signed := make([]byte, 0, len(authDataRaw)+len(clientDataHash))
		signed = append(signed, authDataRaw...)
		signed = append(signed, clientDataHash[:]...)
		if err := credKey.verify(signed, sig); err != nil {
			return WebAuthnCredentialSummary{}, fmt.Errorf("%w: %v", ErrPasskeyVerificationFailed, err)
		}
	default:
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: %s", ErrPasskeyAttestationUnsupported, format)
	}
	credHash := webauthnCredentialIDHash(rawID)
	if err := st.LockPasskeyCredentialIDHash(ctx, tx, credHash); err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	exists, err := st.PasskeyCredentialExists(ctx, tx, credHash)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if exists {
		return WebAuthnCredentialSummary{}, ErrPasskeyCredentialDuplicate
	}
	flags := WebAuthnCredentialFlags{
		UserPresent: authData.Flags&0x01 != 0, UserVerified: authData.Flags&0x04 != 0,
		BackupEligible: authData.Flags&0x08 != 0, BackupState: authData.Flags&0x10 != 0,
	}
	material := mfaPasskeyMaterial{
		Credential: WebAuthnCredential{
			ID: rawID, PublicKeyCOSE: authData.CredentialPublicKeyCOSE,
			SignCount: authData.SignCount, AAGUID: hex.EncodeToString(authData.AAGUID),
			Transports: webauthnCleanTransports(response.Response.Transports),
			Flags:      flags, AttestationFormat: format,
		},
		Nickname: nickname, UserHandle: []byte(params.UserID),
	}
	sealed, err := mfaSealPasskeyMaterial(material, cfg.TokenSecret)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	credID, err := newV7(now)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	rec := &store.MFAAuthenticator{
		ID: credID, TenantID: params.TenantID, AccountID: params.UserID,
		AuthenticatorType: "passkey", CredentialIDHash: credHash,
		EncryptedMaterial: sealed, ProfileVersion: webauthnProfileVersion,
		RealmID: authCtx.RealmID, Status: mfaFactorActive,
		CreatedBy: params.UserID, UpdatedBy: params.UserID,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateMFAAuthenticator(ctx, tx, rec); err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	return WebAuthnCredentialSummary{
		ID: credID, Nickname: nickname, Status: mfaFactorActive, CreatedAt: now,
		BackupEligible: flags.BackupEligible, BackupState: flags.BackupState,
		Transports: material.Credential.Transports,
	}, nil
}

// FinishWebAuthnAuthentication consumes the login challenge, resolves
// the passkey credential, verifies the assertion signature and sign
// count monotonicity, updates the counter, and reports the account.
func FinishWebAuthnAuthentication(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, wcfg WebAuthnConfig, params WebAuthnAuthenticateParams, now time.Time) (WebAuthnAuthentication, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return WebAuthnAuthentication{}, ErrMisconfigured
	}
	wcfg, err := webauthnNormalizeConfig(wcfg)
	if err != nil {
		return WebAuthnAuthentication{}, err
	}
	if err := webauthnValidateBinding(params.Binding); err != nil {
		return WebAuthnAuthentication{}, err
	}
	params.ClientID = strings.TrimSpace(params.ClientID)
	if params.ClientID == "" {
		return WebAuthnAuthentication{}, ErrPasskeyClientRequired
	}
	params.TenantID = strings.TrimSpace(params.TenantID)
	params.ChallengeID = strings.TrimSpace(params.ChallengeID)
	if params.TenantID == "" {
		return WebAuthnAuthentication{}, errors.New("ceremony: tenant is required (from token context)")
	}
	session, err := webauthnConsumeChallenge(ctx, st, tx, cfg, wcfg, params.TenantID, params.ChallengeID,
		"authentication", webauthnAuthBinding(params.Binding, params.ClientID), now)
	if err != nil {
		return WebAuthnAuthentication{}, err
	}
	response := params.Response
	if response.Type != "public-key" {
		return WebAuthnAuthentication{}, fmt.Errorf("%w: credential type must be public-key", ErrPasskeyInvalidResponse)
	}
	rawID, err := webauthnDecodeResponseID(response.ID, response.RawID)
	if err != nil {
		return WebAuthnAuthentication{}, err
	}
	clientDataJSON, err := webauthnDecodeBase64URL(response.Response.ClientDataJSON)
	if err != nil {
		return WebAuthnAuthentication{}, fmt.Errorf("%w: clientDataJSON: %v", ErrPasskeyInvalidResponse, err)
	}
	if err := webauthnVerifyClientData(clientDataJSON, "webauthn.get", session, wcfg); err != nil {
		return WebAuthnAuthentication{}, err
	}
	authDataRaw, err := webauthnDecodeBase64URL(response.Response.AuthenticatorData)
	if err != nil {
		return WebAuthnAuthentication{}, fmt.Errorf("%w: authenticatorData: %v", ErrPasskeyInvalidResponse, err)
	}
	authData, err := webauthnParseAuthData(authDataRaw, false)
	if err != nil {
		return WebAuthnAuthentication{}, err
	}
	if err := webauthnVerifyRPIDHash(authData.RPIDHash, wcfg.RPID); err != nil {
		return WebAuthnAuthentication{}, err
	}
	if err := webauthnVerifyFlags(authData.Flags, true); err != nil {
		return WebAuthnAuthentication{}, err
	}
	signature, err := webauthnDecodeBase64URL(response.Response.Signature)
	if err != nil {
		return WebAuthnAuthentication{}, fmt.Errorf("%w: signature: %v", ErrPasskeyInvalidResponse, err)
	}
	var userHandle []byte
	if strings.TrimSpace(response.Response.UserHandle) != "" {
		userHandle, err = webauthnDecodeBase64URL(response.Response.UserHandle)
		if err != nil {
			return WebAuthnAuthentication{}, fmt.Errorf("%w: userHandle: %v", ErrPasskeyInvalidResponse, err)
		}
	}
	credHash := webauthnCredentialIDHash(rawID)
	row, found, err := st.LookupPasskeyByCredentialHash(ctx, tx, params.TenantID, credHash)
	if err != nil {
		return WebAuthnAuthentication{}, err
	}
	if !found {
		return WebAuthnAuthentication{}, ErrPasskeyCredentialMissing
	}
	material, err := mfaOpenPasskeyMaterial(row.EncryptedMaterial, cfg.TokenSecret)
	if err != nil {
		return WebAuthnAuthentication{}, err
	}
	if !hmac.Equal(material.UserHandle, userHandle) {
		return WebAuthnAuthentication{}, ErrPasskeyCredentialMissing
	}
	if err := mfaCheckAccountUnlocked(ctx, st, tx, params.TenantID, row.AccountID, params.EmailHash, now); err != nil {
		return WebAuthnAuthentication{}, err
	}
	credKey, err := webauthnParseCOSECredentialKey(material.Credential.PublicKeyCOSE)
	if err != nil {
		return WebAuthnAuthentication{}, fmt.Errorf("%w: %v", ErrPasskeyVerificationFailed, err)
	}
	clientDataHash := sha256.Sum256(clientDataJSON)
	signed := make([]byte, 0, len(authDataRaw)+len(clientDataHash))
	signed = append(signed, authDataRaw...)
	signed = append(signed, clientDataHash[:]...)
	if err := credKey.verify(signed, signature); err != nil {
		lockErr := mfaRecordFailure(ctx, st, tx, cfg, params.TenantID, row.AccountID, params.EmailHash, params.IPAddress, "auth.passkey.invalid", now)
		if lockErr != nil {
			return WebAuthnAuthentication{}, lockErr
		}
		return WebAuthnAuthentication{}, fmt.Errorf("%w: %v", ErrPasskeyVerificationFailed, err)
	}
	storedCount := material.Credential.SignCount
	newCount := authData.SignCount
	if newCount <= storedCount && !(newCount == 0 && storedCount == 0) {
		lockErr := mfaRecordFailure(ctx, st, tx, cfg, params.TenantID, row.AccountID, params.EmailHash, params.IPAddress, "auth.passkey.clone_suspected", now)
		if lockErr != nil {
			return WebAuthnAuthentication{}, lockErr
		}
		return WebAuthnAuthentication{}, ErrPasskeyClonedAuthenticator
	}
	material.Credential.SignCount = newCount
	material.Credential.Flags = WebAuthnCredentialFlags{
		UserPresent: authData.Flags&0x01 != 0, UserVerified: authData.Flags&0x04 != 0,
		BackupEligible: authData.Flags&0x08 != 0, BackupState: authData.Flags&0x10 != 0,
	}
	sealed, err := mfaSealPasskeyMaterial(material, cfg.TokenSecret)
	if err != nil {
		return WebAuthnAuthentication{}, err
	}
	updated, err := st.UpdatePasskeyCredentialMaterial(ctx, tx, params.TenantID, row.AccountID, row.ID, sealed, now)
	if err != nil {
		return WebAuthnAuthentication{}, err
	}
	if updated != 1 {
		return WebAuthnAuthentication{}, ErrPasskeyCredentialMissing
	}
	if err := st.ResetAccountFailures(ctx, tx, row.AccountID, now); err != nil {
		return WebAuthnAuthentication{}, err
	}
	if params.EmailHash != "" {
		if err := RecordLoginAttempt(ctx, st, tx, AttemptParams{
			TenantID: params.TenantID, EmailHash: params.EmailHash,
			IpAddress: params.IPAddress, Result: "success",
		}, now); err != nil {
			return WebAuthnAuthentication{}, err
		}
	}
	return WebAuthnAuthentication{TenantID: params.TenantID, UserID: row.AccountID}, nil
}

// ListWebAuthnCredentials lists a tenant member's passkey credentials
// (safe projection; sealed material is never returned).
func ListWebAuthnCredentials(ctx context.Context, st *store.Store, q store.Querier, cfg Config, tenantID, accountID string, now time.Time) ([]WebAuthnCredentialSummary, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	if tenantID == "" || accountID == "" {
		return nil, errors.New("ceremony: tenant and account are required (from token context)")
	}
	member, err := st.IsTenantMember(ctx, q, tenantID, accountID, now)
	if err != nil {
		return nil, err
	}
	if !member {
		return nil, errors.New("ceremony: tenant membership required")
	}
	rows, err := st.ListMFAAuthenticators(ctx, q, tenantID, accountID, []string{"passkey"}, nil)
	if err != nil {
		return nil, err
	}
	out := make([]WebAuthnCredentialSummary, 0, len(rows))
	for _, row := range rows {
		material, err := mfaOpenPasskeyMaterial(row.EncryptedMaterial, cfg.TokenSecret)
		if err != nil {
			return nil, err
		}
		out = append(out, WebAuthnCredentialSummary{
			ID: row.ID, Nickname: material.Nickname, Status: row.Status,
			CreatedAt: row.CreatedAt, LastUsedAt: row.LastUsedAt,
			BackupEligible: material.Credential.Flags.BackupEligible,
			BackupState:    material.Credential.Flags.BackupState,
			Transports:     material.Credential.Transports,
		})
	}
	return out, nil
}

// RenameWebAuthnCredential renames an active passkey credential.
func RenameWebAuthnCredential(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, accountID, id, nickname string, now time.Time) (WebAuthnCredentialSummary, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return WebAuthnCredentialSummary{}, ErrMisconfigured
	}
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	id = strings.TrimSpace(id)
	nickname = strings.TrimSpace(nickname)
	if tenantID == "" || accountID == "" || id == "" {
		return WebAuthnCredentialSummary{}, errors.New("ceremony: tenant, account and credential are required (from token context)")
	}
	if nickname == "" || len(nickname) > webauthnMaxNicknameLen {
		return WebAuthnCredentialSummary{}, fmt.Errorf("%w: passkey nickname is required and must not exceed 120 characters", ErrPasskeyInvalidResponse)
	}
	member, err := st.IsTenantMember(ctx, tx, tenantID, accountID, now)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if !member {
		return WebAuthnCredentialSummary{}, errors.New("ceremony: tenant membership required")
	}
	row, found, err := st.LookupMFAAuthenticator(ctx, tx, tenantID, accountID, id, []string{"passkey"}, []string{mfaFactorActive})
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if !found {
		return WebAuthnCredentialSummary{}, ErrPasskeyCredentialMissing
	}
	material, err := mfaOpenPasskeyMaterial(row.EncryptedMaterial, cfg.TokenSecret)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	material.Nickname = nickname
	sealed, err := mfaSealPasskeyMaterial(material, cfg.TokenSecret)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	updated, err := st.UpdateMFAAuthenticatorDisplay(ctx, tx, tenantID, accountID, id, []string{"passkey"}, sealed, accountID, now)
	if err != nil {
		return WebAuthnCredentialSummary{}, err
	}
	if updated != 1 {
		return WebAuthnCredentialSummary{}, ErrPasskeyCredentialMissing
	}
	return WebAuthnCredentialSummary{
		ID: row.ID, Nickname: nickname, Status: row.Status,
		CreatedAt: row.CreatedAt, LastUsedAt: row.LastUsedAt,
		BackupEligible: material.Credential.Flags.BackupEligible,
		BackupState:    material.Credential.Flags.BackupState,
		Transports:     material.Credential.Transports,
	}, nil
}

// RevokeWebAuthnCredential revokes an active passkey credential.
func RevokeWebAuthnCredential(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, accountID, id string, now time.Time) error {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return ErrMisconfigured
	}
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	id = strings.TrimSpace(id)
	if tenantID == "" || accountID == "" || id == "" {
		return errors.New("ceremony: tenant, account and credential are required (from token context)")
	}
	member, err := st.IsTenantMember(ctx, tx, tenantID, accountID, now)
	if err != nil {
		return err
	}
	if !member {
		return errors.New("ceremony: tenant membership required")
	}
	updated, err := st.SetMFAAuthenticatorStatus(ctx, tx, tenantID, accountID, id,
		[]string{"passkey"}, []string{mfaFactorActive}, mfaFactorRevoked, accountID, now)
	if err != nil {
		return err
	}
	if updated != 1 {
		return ErrPasskeyCredentialMissing
	}
	return nil
}
