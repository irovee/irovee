package ceremony

// Strict OIDC ID-token (compact JWS) verification for the federation provider
// adapter. Supported algorithms are limited to RS256 and ES256 using keys
// resolved from the provider's JWKS endpoint. Verification:
//   - parses exactly three canonical base64url segments;
//   - requires a kid and an allowlisted alg (rejecting none/HMAC/unknown);
//   - rejects duplicate JSON keys, unknown header fields, trailing JSON, and
//     non-fixed-shape claim types;
//   - enforces exact issuer, audience membership, exp/nbf/iat with bounded
//     skew, nonce equality when required, non-empty subject, and strict
//     email_verified handling for email-linking flows.
//
// No constructor performs network I/O. Errors never contain raw tokens,
// claim values, JWKS payloads, or credentials.

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	defaultFederationIDTokenClockSkew = 30 * time.Second
	maxFederationIDTokenClockSkew     = 5 * time.Minute
	defaultFederationJWKSCacheTTL     = 5 * time.Minute
)

// FederationIDTokenClaims is the verified, strictly typed ID-token claim
// projection consumed by the federation ceremony.
type FederationIDTokenClaims struct {
	Issuer        string
	Subject       string
	Audience      []string
	ExpiresAt     time.Time
	NotBefore     *time.Time
	IssuedAt      *time.Time
	Nonce         string
	Email         string
	EmailVerified *bool
}

// FederationIDTokenVerifyOptions carries per-verification expectations.
type FederationIDTokenVerifyOptions struct {
	Nonce                string
	RequireNonce         bool
	RequireVerifiedEmail bool
}

// FederationIDTokenVerifierConfig configures a standalone verifier. All
// network-facing defaults mirror the strict federation provider HTTP client.
type FederationIDTokenVerifierConfig struct {
	Issuer           string
	ClientID         string
	JWKSURI          string
	ClockSkew        time.Duration
	JWKSCacheTTL     time.Duration
	Timeout          time.Duration
	MaxResponseBytes int64
	Transport        http.RoundTripper
	HTTPClient       *http.Client
	FetchJWKS        func(ctx context.Context, jwksURI string) ([]byte, error)
	Now              func() time.Time
}

// FederationIDTokenVerifier verifies ID tokens against one issuer/client/JWKS
// binding while caching validated verification keys.
type FederationIDTokenVerifier struct {
	issuer    string
	clientID  string
	jwksURI   string
	clockSkew time.Duration
	now       func() time.Time
	cache     *federationJWKSCache
}

// NewFederationIDTokenVerifier validates configuration and builds a verifier
// without performing network I/O.
func NewFederationIDTokenVerifier(cfg FederationIDTokenVerifierConfig) (*FederationIDTokenVerifier, error) {
	issuer := strings.TrimSpace(cfg.Issuer)
	clientID := strings.TrimSpace(cfg.ClientID)
	jwksURI := strings.TrimSpace(cfg.JWKSURI)
	if issuer == "" {
		return nil, federationErr("federation.misconfigured", "provider id_token issuer is not configured")
	}
	if clientID == "" {
		return nil, federationErr("federation.misconfigured", "provider id_token client_id is not configured")
	}
	if jwksURI == "" {
		return nil, federationErr("federation.misconfigured", "provider id_token jwks URI is not configured")
	}
	if err := validateFederationProviderURL(jwksURI); err != nil {
		return nil, federationErrCause("federation.misconfigured", "provider id_token jwks URL is invalid", err)
	}
	skew := cfg.ClockSkew
	if skew < 0 {
		return nil, federationErr("federation.misconfigured", "provider id_token clock skew must not be negative")
	}
	if skew == 0 {
		skew = defaultFederationIDTokenClockSkew
	}
	if skew > maxFederationIDTokenClockSkew {
		return nil, federationErr("federation.misconfigured", "provider id_token clock skew exceeds bound")
	}
	ttl := cfg.JWKSCacheTTL
	if ttl < 0 {
		return nil, federationErr("federation.misconfigured", "provider jwks cache TTL must not be negative")
	}
	if ttl == 0 {
		ttl = defaultFederationJWKSCacheTTL
	}
	timeout := cfg.Timeout
	if timeout < 0 {
		return nil, federationErr("federation.misconfigured", "provider jwks timeout must not be negative")
	}
	if timeout == 0 {
		timeout = defaultFederationProviderTimeout
	}
	maxBytes := cfg.MaxResponseBytes
	if maxBytes < 0 {
		return nil, federationErr("federation.misconfigured", "provider jwks max response bytes must not be negative")
	}
	if maxBytes == 0 {
		maxBytes = defaultFederationProviderMaxBytes
	}
	now := cfg.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	fetch := cfg.FetchJWKS
	if fetch == nil {
		fetcher, err := newFederationJWKSHTTPFetcher(federationJWKSHTTPFetcherConfig{
			timeout: timeout, maxBytes: maxBytes,
			transport: cfg.Transport, client: cfg.HTTPClient,
		})
		if err != nil {
			return nil, err
		}
		fetch = fetcher.fetch
	}
	return &FederationIDTokenVerifier{
		issuer: issuer, clientID: clientID, jwksURI: jwksURI,
		clockSkew: skew, now: now,
		cache: newFederationJWKSCache(federationJWKSCacheConfig{ttl: ttl, now: now, fetch: fetch}),
	}, nil
}

// Verify validates rawToken signature and claims against the configured
// issuer/client_id/JWKS and per-call nonce/email expectations.
func (v *FederationIDTokenVerifier) Verify(ctx context.Context, rawToken string, opts FederationIDTokenVerifyOptions) (FederationIDTokenClaims, error) {
	if v == nil {
		return FederationIDTokenClaims{}, federationErr("federation.misconfigured", "provider id_token verifier is nil")
	}
	return verifyFederationIDToken(ctx, v.cache, rawToken, federationIDTokenExpectations{
		Issuer: v.issuer, ClientID: v.clientID, JWKSURI: v.jwksURI,
		Nonce: opts.Nonce, RequireNonce: opts.RequireNonce,
		RequireVerifiedEmail: opts.RequireVerifiedEmail,
	}, v.now, v.clockSkew)
}

type federationIDTokenExpectations struct {
	Issuer               string
	ClientID             string
	JWKSURI              string
	Nonce                string
	RequireNonce         bool
	RequireVerifiedEmail bool
}

type federationIDTokenHeader struct {
	Alg  string   `json:"alg"`
	Kid  string   `json:"kid"`
	Typ  string   `json:"typ"`
	Cty  string   `json:"cty"`
	Crit []string `json:"crit"`
}

type federationIDTokenClaimsDocument struct {
	Issuer            json.RawMessage `json:"iss"`
	Subject           json.RawMessage `json:"sub"`
	Audience          json.RawMessage `json:"aud"`
	Expiration        json.RawMessage `json:"exp"`
	NotBefore         json.RawMessage `json:"nbf"`
	IssuedAt          json.RawMessage `json:"iat"`
	JWTID             json.RawMessage `json:"jti"`
	Nonce             json.RawMessage `json:"nonce"`
	ACR               json.RawMessage `json:"acr"`
	AMR               json.RawMessage `json:"amr"`
	AuthorizedParty   json.RawMessage `json:"azp"`
	AccessTokenHash   json.RawMessage `json:"at_hash"`
	CodeHash          json.RawMessage `json:"c_hash"`
	StateHash         json.RawMessage `json:"s_hash"`
	AuthTime          json.RawMessage `json:"auth_time"`
	SessionID         json.RawMessage `json:"sid"`
	Email             json.RawMessage `json:"email"`
	EmailVerified     json.RawMessage `json:"email_verified"`
	Name              json.RawMessage `json:"name"`
	GivenName         json.RawMessage `json:"given_name"`
	FamilyName        json.RawMessage `json:"family_name"`
	MiddleName        json.RawMessage `json:"middle_name"`
	Nickname          json.RawMessage `json:"nickname"`
	PreferredUsername json.RawMessage `json:"preferred_username"`
	Profile           json.RawMessage `json:"profile"`
	Picture           json.RawMessage `json:"picture"`
	Website           json.RawMessage `json:"website"`
	Gender            json.RawMessage `json:"gender"`
	Birthdate         json.RawMessage `json:"birthdate"`
	Zoneinfo          json.RawMessage `json:"zoneinfo"`
	Locale            json.RawMessage `json:"locale"`
	PhoneNumber       json.RawMessage `json:"phone_number"`
	PhoneNumberVerify json.RawMessage `json:"phone_number_verified"`
	Address           json.RawMessage `json:"address"`
	UpdatedAt         json.RawMessage `json:"updated_at"`
}

func verifyFederationIDToken(ctx context.Context, cache *federationJWKSCache, rawToken string, exp federationIDTokenExpectations, nowFn func() time.Time, skew time.Duration) (FederationIDTokenClaims, error) {
	if cache == nil {
		return FederationIDTokenClaims{}, federationErr("federation.misconfigured", "provider jwks cache is not configured")
	}
	if strings.TrimSpace(exp.Issuer) == "" || strings.TrimSpace(exp.ClientID) == "" || strings.TrimSpace(exp.JWKSURI) == "" {
		return FederationIDTokenClaims{}, federationErr("federation.misconfigured", "provider id_token verification configuration is incomplete")
	}
	if skew < 0 || skew > maxFederationIDTokenClockSkew {
		return FederationIDTokenClaims{}, federationErr("federation.misconfigured", "provider id_token clock skew is outside allowed bounds")
	}
	if exp.RequireNonce && strings.TrimSpace(exp.Nonce) == "" {
		return FederationIDTokenClaims{}, federationErr("federation.misconfigured", "provider id_token expected nonce is required")
	}
	if strings.TrimSpace(rawToken) == "" {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is required")
	}
	if strings.ContainsAny(rawToken, " \t\r\n") {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is malformed")
	}
	parts := strings.Split(rawToken, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is malformed")
	}
	headerRaw, err := decodeFederationBase64URLStrict(parts[0])
	if err != nil {
		return FederationIDTokenClaims{}, federationErrCause("federation.provider_contract", "provider id_token header encoding is invalid", err)
	}
	payloadRaw, err := decodeFederationBase64URLStrict(parts[1])
	if err != nil {
		return FederationIDTokenClaims{}, federationErrCause("federation.provider_contract", "provider id_token payload encoding is invalid", err)
	}
	signature, err := decodeFederationBase64URLStrict(parts[2])
	if err != nil || len(signature) == 0 {
		return FederationIDTokenClaims{}, federationErrCause("federation.provider_contract", "provider id_token signature encoding is invalid", err)
	}

	var header federationIDTokenHeader
	if err := decodeFederationStrictJSONObject(headerRaw, &header); err != nil {
		return FederationIDTokenClaims{}, federationErrCause("federation.provider_contract", "provider id_token header contract failed", err)
	}
	alg := header.Alg
	switch alg {
	case "RS256", "ES256":
	default:
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token algorithm is not supported")
	}
	kid := header.Kid
	if strings.TrimSpace(kid) == "" {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is missing kid")
	}
	if header.Typ != "" && !strings.EqualFold(strings.TrimSpace(header.Typ), "JWT") {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token typ is not supported")
	}
	if header.Cty != "" {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token nested tokens are not supported")
	}
	if len(header.Crit) > 0 {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token critical headers are not supported")
	}

	keys, err := cache.keysFor(ctx, exp.JWKSURI, false)
	if err != nil {
		return FederationIDTokenClaims{}, err
	}
	key, ok := keys[kid]
	if !ok {
		keys, err = cache.keysFor(ctx, exp.JWKSURI, true)
		if err != nil {
			return FederationIDTokenClaims{}, err
		}
		key, ok = keys[kid]
		if !ok {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token signing key was not found")
		}
	}
	if key.alg != "" && key.alg != alg {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token signing key algorithm does not match")
	}
	signingInput := []byte(parts[0] + "." + parts[1])
	digest := sha256.Sum256(signingInput)
	switch alg {
	case "RS256":
		pub, ok := key.public.(*rsa.PublicKey)
		if !ok || pub == nil {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token signing key type does not match")
		}
		if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], signature); err != nil {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token signature is invalid")
		}
	case "ES256":
		pub, ok := key.public.(*ecdsa.PublicKey)
		if !ok || pub == nil || !sameCurve(pub.Curve, elliptic.P256()) {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token signing key type does not match")
		}
		if len(signature) != 64 {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token signature is invalid")
		}
		r := new(big.Int).SetBytes(signature[:32])
		s := new(big.Int).SetBytes(signature[32:])
		if r.Sign() <= 0 || s.Sign() <= 0 || !ecdsa.Verify(pub, digest[:], r, s) {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token signature is invalid")
		}
	}

	var doc federationIDTokenClaimsDocument
	if err := decodeFederationStrictJSONObject(payloadRaw, &doc); err != nil {
		return FederationIDTokenClaims{}, federationErrCause("federation.provider_contract", "provider id_token payload contract failed", err)
	}
	issuer, _, err := parseFederationStringClaim(doc.Issuer, true, "iss")
	if err != nil {
		return FederationIDTokenClaims{}, err
	}
	if issuer != exp.Issuer {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token issuer does not match")
	}
	subject, _, err := parseFederationStringClaim(doc.Subject, true, "sub")
	if err != nil {
		return FederationIDTokenClaims{}, err
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is missing sub")
	}
	audiences, err := parseFederationAudienceClaim(doc.Audience)
	if err != nil {
		return FederationIDTokenClaims{}, err
	}
	audienceOK := false
	for _, audience := range audiences {
		if audience == exp.ClientID {
			audienceOK = true
			break
		}
	}
	if !audienceOK {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token audience does not include client")
	}

	now := federationClockNow(nowFn)
	expSeconds, present, err := parseFederationIntegralClaim(doc.Expiration, "exp")
	if err != nil {
		return FederationIDTokenClaims{}, err
	}
	if !present {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is missing exp")
	}
	if expSeconds <= 0 {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token exp is invalid")
	}
	expiresAt := time.Unix(expSeconds, 0).UTC()
	if now.After(expiresAt.Add(skew)) {
		return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is expired")
	}
	var notBefore *time.Time
	if nbfSeconds, present, err := parseFederationIntegralClaim(doc.NotBefore, "nbf"); err != nil {
		return FederationIDTokenClaims{}, err
	} else if present {
		if nbfSeconds <= 0 {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token nbf is invalid")
		}
		t := time.Unix(nbfSeconds, 0).UTC()
		if now.Add(skew).Before(t) {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is not yet valid")
		}
		notBefore = &t
	}
	var issuedAt *time.Time
	if iatSeconds, present, err := parseFederationIntegralClaim(doc.IssuedAt, "iat"); err != nil {
		return FederationIDTokenClaims{}, err
	} else if present {
		if iatSeconds <= 0 {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token iat is invalid")
		}
		t := time.Unix(iatSeconds, 0).UTC()
		if now.Add(skew).Before(t) {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token iat is in the future")
		}
		issuedAt = &t
	}
	nonce, noncePresent, err := parseFederationStringClaim(doc.Nonce, false, "nonce")
	if err != nil {
		return FederationIDTokenClaims{}, err
	}
	if exp.RequireNonce {
		if !noncePresent || nonce == "" {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is missing nonce")
		}
		if subtle.ConstantTimeCompare([]byte(nonce), []byte(exp.Nonce)) != 1 {
			return FederationIDTokenClaims{}, ErrFederationNonceMismatch
		}
	}
	email, emailPresent, err := parseFederationStringClaim(doc.Email, false, "email")
	if err != nil {
		return FederationIDTokenClaims{}, err
	}
	if emailPresent {
		email = strings.TrimSpace(email)
		if email == "" {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token email is invalid")
		}
	}
	emailVerified, emailVerifiedPresent, err := parseFederationBoolClaim(doc.EmailVerified)
	if err != nil {
		return FederationIDTokenClaims{}, err
	}
	if exp.RequireVerifiedEmail {
		if !emailPresent {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is missing email")
		}
		if !emailVerifiedPresent {
			return FederationIDTokenClaims{}, federationErr("federation.provider_contract", "provider id_token is missing email_verified")
		}
		if !emailVerified {
			return FederationIDTokenClaims{}, ErrFederationEmailUnverified
		}
	}
	claims := FederationIDTokenClaims{
		Issuer: issuer, Subject: subject, Audience: audiences,
		ExpiresAt: expiresAt, NotBefore: notBefore, IssuedAt: issuedAt,
		Nonce: nonce, Email: email,
	}
	if emailVerifiedPresent {
		value := emailVerified
		claims.EmailVerified = &value
	}
	return claims, nil
}

// decodeFederationBase64URLStrict decodes an unpadded canonical base64url
// segment. Padding, whitespace, non-url characters, and non-canonical trailing
// bits are rejected.
func decodeFederationBase64URLStrict(segment string) ([]byte, error) {
	if segment == "" {
		return nil, errors.New("base64url segment is empty")
	}
	for i := 0; i < len(segment); i++ {
		c := segment[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return nil, errors.New("base64url segment contains invalid characters")
		}
	}
	if len(segment)%4 == 1 {
		return nil, errors.New("base64url segment length is invalid")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(segment)
	if err != nil {
		return nil, errors.New("base64url segment is malformed")
	}
	if base64.RawURLEncoding.EncodeToString(decoded) != segment {
		return nil, errors.New("base64url segment is not canonical")
	}
	return decoded, nil
}

// decodeFederationStrictJSONObject decodes one JSON object with duplicate key
// rejection, unknown-field rejection, and trailing-value rejection.
func decodeFederationStrictJSONObject(raw []byte, dst any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("value must be a single json object")
	}
	if err := rejectDuplicateFederationJSONKeys(trimmed); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("json does not match fixed contract")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("value contains trailing json")
	}
	return nil
}

func rejectDuplicateFederationJSONKeys(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return errors.New("json is malformed")
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return errors.New("value must be a json object")
	}
	if err := scanFederationJSONObject(dec); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("value contains trailing json")
	}
	return nil
}

func scanFederationJSONObject(dec *json.Decoder) error {
	seen := map[string]struct{}{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return errors.New("json object key is malformed")
		}
		key, ok := tok.(string)
		if !ok {
			return errors.New("json object key is malformed")
		}
		if _, duplicate := seen[key]; duplicate {
			return errors.New("json contains duplicate keys")
		}
		seen[key] = struct{}{}
		if err := scanFederationJSONValue(dec); err != nil {
			return err
		}
	}
	tok, err := dec.Token()
	if err != nil {
		return errors.New("json object is malformed")
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '}' {
		return errors.New("json object is malformed")
	}
	return nil
}

func scanFederationJSONValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return errors.New("json value is malformed")
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		return scanFederationJSONObject(dec)
	case '[':
		for dec.More() {
			if err := scanFederationJSONValue(dec); err != nil {
				return err
			}
		}
		end, err := dec.Token()
		if err != nil {
			return errors.New("json array is malformed")
		}
		endDelim, ok := end.(json.Delim)
		if !ok || endDelim != ']' {
			return errors.New("json array is malformed")
		}
		return nil
	default:
		return errors.New("json value is malformed")
	}
}

func parseFederationStringClaim(raw json.RawMessage, required bool, name string) (string, bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		if required {
			return "", false, federationErr("federation.provider_contract", "provider id_token is missing "+name)
		}
		return "", false, nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return "", true, federationErr("federation.provider_contract", "provider id_token claim "+name+" is invalid")
	}
	var value string
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return "", true, federationErrCause("federation.provider_contract", "provider id_token claim "+name+" is invalid", errors.New("claim is not a string"))
	}
	if required && value == "" {
		return "", true, federationErr("federation.provider_contract", "provider id_token is missing "+name)
	}
	return value, true, nil
}

func parseFederationAudienceClaim(raw json.RawMessage) ([]string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, federationErr("federation.provider_contract", "provider id_token is missing aud")
	}
	if trimmed[0] == '"' {
		var single string
		if err := json.Unmarshal(trimmed, &single); err != nil || single == "" {
			return nil, federationErr("federation.provider_contract", "provider id_token aud is invalid")
		}
		return []string{single}, nil
	}
	if trimmed[0] != '[' {
		return nil, federationErr("federation.provider_contract", "provider id_token aud is invalid")
	}
	var list []string
	if err := json.Unmarshal(trimmed, &list); err != nil || len(list) == 0 {
		return nil, federationErr("federation.provider_contract", "provider id_token aud is invalid")
	}
	for _, item := range list {
		if item == "" {
			return nil, federationErr("federation.provider_contract", "provider id_token aud is invalid")
		}
	}
	return list, nil
}

func parseFederationIntegralClaim(raw json.RawMessage, name string) (int64, bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return 0, false, nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return 0, true, federationErr("federation.provider_contract", "provider id_token claim "+name+" is invalid")
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return 0, true, federationErr("federation.provider_contract", "provider id_token claim "+name+" is invalid")
	}
	number, ok := value.(json.Number)
	if !ok {
		return 0, true, federationErr("federation.provider_contract", "provider id_token claim "+name+" is invalid")
	}
	text := number.String()
	if strings.ContainsAny(text, ".eE") {
		return 0, true, federationErr("federation.provider_contract", "provider id_token claim "+name+" is invalid")
	}
	out, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, true, federationErr("federation.provider_contract", "provider id_token claim "+name+" is invalid")
	}
	return out, true, nil
}

func parseFederationBoolClaim(raw json.RawMessage) (bool, bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return false, false, nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return false, true, federationErr("federation.provider_contract", "provider id_token claim email_verified is invalid")
	}
	var value bool
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return false, true, federationErrCause("federation.provider_contract", "provider id_token claim email_verified is invalid", errors.New("claim is not a boolean"))
	}
	return value, true, nil
}
