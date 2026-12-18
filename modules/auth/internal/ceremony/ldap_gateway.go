package ceremony

// LDAP/AD directory authentication adapter (gateway-first).
//
// The primary deployment is a strict HTTP directory gateway: the adapter
// sends one fixed-shape POST for one configured connection and never talks to
// an LDAP server directly. The client:
//   - performs no network I/O at construction;
//   - requires explicit enablement and HTTPS (loopback HTTP only for local
//     substitutes) with no redirects;
//   - bounds request/response sizes and timeouts;
//   - resolves optional gateway bearer credentials only through the
//     allowlisted secret resolver and never includes them in errors;
//   - sends fixed JSON fields (connection_id, profile, bind_identity,
//     password, search_base, filter_key, stable_identifier, attributes) and
//     never accepts a caller-supplied LDAP filter;
//   - decodes one fixed-shape JSON response with unknown/trailing/duplicate
//     key rejection, bounded groups/values, allowlisted group mapping, and
//     response identity matching the normalized requested identity.
//
// Directory passwords exist only in request memory for the duration of the
// call; they are never logged, persisted, audited, or included in errors.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultLDAPGatewayTimeout          = 10 * time.Second
	MaxLDAPGatewayTimeout              = 2 * time.Minute
	DefaultLDAPGatewayMaxRequestBytes  = 64 << 10
	MaxLDAPGatewayMaxRequestBytes      = 1 << 20
	DefaultLDAPGatewayMaxResponseBytes = 1 << 20
	MaxLDAPGatewayMaxResponseBytes     = 16 << 20
	LDAPGatewayAuthenticatePath        = "/v1/directory/authenticate"
	ldapGatewayUserAgent               = "irovee-auth-ldap-gateway/1"
	ldapGatewayMaxJSONDepth            = 16
)

// LDAPDirectoryAuthenticationRequest is the configured directory bind/search
// request passed to an LDAP/AD adapter. Password is sensitive and must never
// be logged or returned in errors.
type LDAPDirectoryAuthenticationRequest struct {
	ConnectionID        string
	Profile             LDAPDirectoryProfile
	BindIdentity        string
	Password            string
	SearchBase          string
	FilterKey           string
	StableIdentifier    string
	Attributes          []string
	GroupAllowlist      []string
	CredentialSecretRef string
}

// LDAPDirectoryAuthenticationResult is the verified directory identity
// projection returned by an LDAP/AD adapter. It never grants permissions,
// tenant authority, or sessions by itself.
type LDAPDirectoryAuthenticationResult struct {
	BindIdentity      string
	Subject           string
	DistinguishedName string
	Email             string
	EmailVerified     bool
	DisplayName       string
	Groups            []string
	AccountStatus     string
	AuthenticatedAt   time.Time
}

// LDAPDirectoryAuthenticator is the narrow directory bind/search port.
type LDAPDirectoryAuthenticator interface {
	Authenticate(ctx context.Context, req LDAPDirectoryAuthenticationRequest) (LDAPDirectoryAuthenticationResult, error)
}

// LDAPGatewayClientConfig configures the strict HTTP directory gateway client.
// Enabled defaults to false and must be set explicitly.
type LDAPGatewayClientConfig struct {
	Enabled             bool
	GatewayURL          string
	Timeout             time.Duration
	MaxRequestBytes     int64
	MaxResponseBytes    int64
	Transport           http.RoundTripper
	SecretResolver      FederationSecretResolver
	CredentialSecretRef string
	Now                 func() time.Time
}

// LDAPGatewayClient implements LDAPDirectoryAuthenticator over a strict HTTP
// directory gateway.
type LDAPGatewayClient struct {
	httpClient          *http.Client
	gatewayBaseURL      string
	maxRequestBytes     int64
	maxResponseBytes    int64
	secretResolver      FederationSecretResolver
	credentialSecretRef string
	now                 func() time.Time
}

var (
	_ LDAPDirectoryAuthenticator = (*LDAPGatewayClient)(nil)
	_ FederationProtocolAdapter  = (*LDAPGatewayClient)(nil)
)

// Protocol identifies the LDAP adapter family. AD runs through the explicit
// AD profile on this same adapter.
func (c *LDAPGatewayClient) Protocol() FederationProtocolKind {
	return FederationProtocolLDAP
}

func validateLDAPGatewayBaseURL(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", errors.New("gateway URL is required")
	}
	if err := validateFederationProviderURL(value); err != nil {
		return "", err
	}
	u, err := url.Parse(value)
	if err != nil {
		return "", errors.New("gateway URL is malformed")
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", errors.New("gateway URL must not carry query or fragment")
	}
	if u.Path != "" && u.Path != "/" {
		return "", errors.New("gateway URL must be a base URL without a path")
	}
	return strings.TrimRight(value, "/"), nil
}

func ldapValidSecretRefValue(ref string) bool {
	if ref == "" || len(ref) > 512 {
		return false
	}
	for _, r := range ref {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == ':' || r == '/' || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// NewLDAPDirectoryGatewayClient constructs the strict gateway client without
// performing network I/O. Disabled or malformed configuration fails closed.
func NewLDAPDirectoryGatewayClient(cfg LDAPGatewayClientConfig) (*LDAPGatewayClient, error) {
	if !cfg.Enabled {
		return nil, federationErr("federation.misconfigured", "ldap directory gateway adapter is disabled")
	}
	if cfg.Timeout < 0 {
		return nil, federationErr("federation.misconfigured", "ldap gateway timeout must not be negative")
	}
	if cfg.Timeout > MaxLDAPGatewayTimeout {
		return nil, federationErr("federation.misconfigured", "ldap gateway timeout exceeds bound")
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = DefaultLDAPGatewayTimeout
	}
	if cfg.MaxRequestBytes < 0 {
		return nil, federationErr("federation.misconfigured", "ldap gateway max request bytes must not be negative")
	}
	if cfg.MaxRequestBytes > MaxLDAPGatewayMaxRequestBytes {
		return nil, federationErr("federation.misconfigured", "ldap gateway max request bytes exceeds bound")
	}
	maxRequestBytes := cfg.MaxRequestBytes
	if maxRequestBytes == 0 {
		maxRequestBytes = DefaultLDAPGatewayMaxRequestBytes
	}
	if cfg.MaxResponseBytes < 0 {
		return nil, federationErr("federation.misconfigured", "ldap gateway max response bytes must not be negative")
	}
	if cfg.MaxResponseBytes > MaxLDAPGatewayMaxResponseBytes {
		return nil, federationErr("federation.misconfigured", "ldap gateway max response bytes exceeds bound")
	}
	maxResponseBytes := cfg.MaxResponseBytes
	if maxResponseBytes == 0 {
		maxResponseBytes = DefaultLDAPGatewayMaxResponseBytes
	}
	baseURL, err := validateLDAPGatewayBaseURL(cfg.GatewayURL)
	if err != nil {
		return nil, federationErr("federation.misconfigured", "ldap gateway URL is invalid")
	}
	credentialRef := strings.TrimSpace(cfg.CredentialSecretRef)
	if credentialRef != "" {
		if !ldapValidSecretRefValue(credentialRef) {
			return nil, federationErr("federation.misconfigured", "ldap gateway credential secret reference is invalid")
		}
		if cfg.SecretResolver == nil {
			return nil, federationErr("federation.misconfigured", "ldap gateway secret resolver is not configured")
		}
	}
	now := cfg.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	hc := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: cfg.Transport,
	}
	return &LDAPGatewayClient{
		httpClient:          hc,
		gatewayBaseURL:      baseURL,
		maxRequestBytes:     maxRequestBytes,
		maxResponseBytes:    maxResponseBytes,
		secretResolver:      cfg.SecretResolver,
		credentialSecretRef: credentialRef,
		now:                 now,
	}, nil
}

func ldapSafeGatewayToken(raw string, maxLen int) bool {
	if raw == "" || len(raw) > maxLen {
		return false
	}
	for _, r := range raw {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' || r == ':') {
			return false
		}
	}
	return true
}

func normalizeLDAPDirectoryAuthenticationRequest(req LDAPDirectoryAuthenticationRequest) (LDAPDirectoryAuthenticationRequest, error) {
	out := req
	connectionID := strings.TrimSpace(req.ConnectionID)
	if !ldapSafeGatewayToken(connectionID, 128) {
		return out, federationErr("federation.invalid_request", "directory connection_id is invalid")
	}
	out.ConnectionID = connectionID
	profile, err := NormalizeLDAPDirectoryProfile(string(req.Profile))
	if err != nil {
		return out, err
	}
	out.Profile = profile
	bindIdentity, err := NormalizeLDAPDirectoryBindIdentity(req.BindIdentity)
	if err != nil {
		return out, err
	}
	out.BindIdentity = bindIdentity
	if req.Password == "" {
		return out, federationErr("federation.directory_credentials_invalid", "directory password is required")
	}
	if len(req.Password) > LDAPDirectoryMaxPasswordLength {
		return out, federationErr("federation.invalid_request", "directory password exceeds bound")
	}
	searchBase, err := NormalizeLDAPDirectorySearchBase(req.SearchBase)
	if err != nil {
		return out, err
	}
	out.SearchBase = searchBase
	filterKey, stableIdentifier, attributes, err := normalizeLDAPDirectoryQueryOptions(profile, req.FilterKey, req.StableIdentifier, req.Attributes)
	if err != nil {
		return out, err
	}
	out.FilterKey = filterKey
	out.StableIdentifier = stableIdentifier
	out.Attributes = attributes
	groups, err := normalizeLDAPDirectoryGroupAllowlist(req.GroupAllowlist)
	if err != nil {
		return out, err
	}
	out.GroupAllowlist = groups
	ref := strings.TrimSpace(req.CredentialSecretRef)
	if ref != "" && !ldapValidSecretRefValue(ref) {
		return out, federationErr("federation.connection_invalid", "ldap gateway credential secret reference is invalid")
	}
	out.CredentialSecretRef = ref
	return out, nil
}

type ldapGatewayRequestDocument struct {
	ConnectionID     string   `json:"connection_id"`
	Profile          string   `json:"profile"`
	BindIdentity     string   `json:"bind_identity"`
	Password         string   `json:"password"`
	SearchBase       string   `json:"search_base"`
	FilterKey        string   `json:"filter_key"`
	StableIdentifier string   `json:"stable_identifier"`
	Attributes       []string `json:"attributes"`
}

type ldapGatewayResponseDocument struct {
	BindIdentity  *string  `json:"bind_identity"`
	Subject       *string  `json:"subject"`
	DN            *string  `json:"dn"`
	Email         *string  `json:"email"`
	EmailVerified *bool    `json:"email_verified"`
	DisplayName   *string  `json:"display_name"`
	Groups        []string `json:"groups"`
	AccountStatus *string  `json:"account_status"`
}

func ldapJSONDepthWithinLimit(raw []byte, maxDepth int) bool {
	depth := 0
	inString := false
	escaped := false
	for _, b := range raw {
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if b == '\\' {
				escaped = true
				continue
			}
			if b == '"' {
				inString = false
			}
			continue
		}
		switch b {
		case '"':
			inString = true
		case '{', '[':
			depth++
			if depth > maxDepth {
				return false
			}
		case '}', ']':
			if depth == 0 {
				return false
			}
			depth--
		}
	}
	return true
}

func decodeLDAPGatewayStrictJSON(raw []byte, dst any) error {
	if !ldapJSONDepthWithinLimit(raw, ldapGatewayMaxJSONDepth) {
		return errors.New("json nesting exceeds limit")
	}
	return decodeFederationStrictJSONObject(raw, dst)
}

func ldapGatewayHTTPError(status int) error {
	switch {
	case status >= 300 && status < 400:
		return federationErrf("federation.provider_contract", "directory gateway redirect was rejected (status %d)", status)
	case status == http.StatusBadRequest:
		return federationErrf("federation.provider_contract", "directory gateway rejected request (status %d)", status)
	case status == http.StatusUnauthorized:
		return federationErr("federation.directory_credentials_invalid", "directory credentials are invalid")
	case status == http.StatusForbidden:
		return federationErr("federation.directory_account_disabled", "directory account is disabled")
	case status == http.StatusNotFound:
		return federationErr("federation.directory_identity_not_found", "directory identity was not found")
	case status == http.StatusLocked:
		return federationErr("federation.directory_account_locked", "directory account is locked")
	case status == http.StatusTooManyRequests:
		return federationErr("federation.rate_limited", "directory gateway rate limit exceeded")
	case status >= 500 && status < 600:
		return federationErrf("federation.provider_unavailable", "directory gateway returned status %d", status)
	default:
		return federationErrf("federation.provider_contract", "directory gateway returned status %d", status)
	}
}

func validateLDAPDirectoryAuthenticationResult(result LDAPDirectoryAuthenticationResult, expectedBindIdentity string, groupAllowlist []string) (LDAPDirectoryAuthenticationResult, error) {
	out := result
	normalizedBind, err := NormalizeLDAPDirectoryBindIdentity(result.BindIdentity)
	if err != nil {
		return out, federationErr("federation.provider_contract", "directory identity response bind_identity is invalid")
	}
	if normalizedBind != expectedBindIdentity {
		return out, ErrFederationSubjectMismatch
	}
	out.BindIdentity = normalizedBind
	out.Subject = strings.TrimSpace(result.Subject)
	if !ldapValidIdentifierString(out.Subject, LDAPDirectoryMaxSubjectLength) {
		return out, federationErr("federation.provider_contract", "directory identity response subject is missing or invalid")
	}
	out.DistinguishedName = strings.TrimSpace(result.DistinguishedName)
	if !ldapValidIdentifierString(out.DistinguishedName, LDAPDirectoryMaxDNLength) {
		return out, federationErr("federation.provider_contract", "directory identity response dn is missing or invalid")
	}
	email, emailErr := normalizeLDAPDirectoryEmail(result.Email)
	if emailErr != nil {
		return out, federationErr("federation.provider_contract", "directory identity response email is missing or invalid")
	}
	out.Email = email
	out.DisplayName = strings.TrimSpace(result.DisplayName)
	if out.DisplayName != "" && !ldapValidIdentifierString(out.DisplayName, LDAPDirectoryMaxDisplayNameLength) {
		return out, federationErr("federation.provider_contract", "directory identity response display_name is invalid")
	}
	status := strings.ToLower(strings.TrimSpace(result.AccountStatus))
	switch status {
	case "active":
		out.AccountStatus = "active"
	case "disabled", "suspended":
		return out, federationErr("federation.directory_account_disabled", "directory account is disabled")
	case "locked":
		return out, federationErr("federation.directory_account_locked", "directory account is locked")
	case "not_found", "unknown":
		return out, federationErr("federation.directory_identity_not_found", "directory identity was not found")
	default:
		return out, federationErr("federation.provider_contract", "directory identity response account_status is invalid")
	}
	groups, err := filterLDAPDirectoryGroups(result.Groups, groupAllowlist)
	if err != nil {
		return out, err
	}
	out.Groups = groups
	return out, nil
}

func (c *LDAPGatewayClient) resolveGatewayCredential(ctx context.Context, requestRef string) (string, error) {
	ref := strings.TrimSpace(requestRef)
	if ref == "" {
		ref = c.credentialSecretRef
	}
	if ref == "" {
		return "", nil
	}
	if !ldapValidSecretRefValue(ref) {
		return "", federationErr("federation.connection_invalid", "ldap gateway credential secret reference is invalid")
	}
	if c.secretResolver == nil {
		return "", federationErr("federation.connection_invalid", "ldap gateway secret resolver is not configured")
	}
	secret, err := c.secretResolver(ctx, ref)
	if err != nil {
		return "", federationErr("federation.connection_invalid", "ldap gateway credential is unavailable")
	}
	value := strings.TrimSpace(secret)
	if value == "" || len(value) > 4096 || !ldapValidIdentifierString(value, 4096) || strings.ContainsAny(value, " \t") {
		return "", federationErr("federation.connection_invalid", "ldap gateway credential is invalid")
	}
	return value, nil
}

// Authenticate performs one strict directory bind/search through the gateway.
func (c *LDAPGatewayClient) Authenticate(ctx context.Context, req LDAPDirectoryAuthenticationRequest) (LDAPDirectoryAuthenticationResult, error) {
	if c == nil {
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.misconfigured", "ldap gateway client is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	normalized, err := normalizeLDAPDirectoryAuthenticationRequest(req)
	if err != nil {
		return LDAPDirectoryAuthenticationResult{}, err
	}
	bearer, err := c.resolveGatewayCredential(ctx, normalized.CredentialSecretRef)
	if err != nil {
		return LDAPDirectoryAuthenticationResult{}, err
	}
	doc := ldapGatewayRequestDocument{
		ConnectionID:     normalized.ConnectionID,
		Profile:          string(normalized.Profile),
		BindIdentity:     normalized.BindIdentity,
		Password:         normalized.Password,
		SearchBase:       normalized.SearchBase,
		FilterKey:        normalized.FilterKey,
		StableIdentifier: normalized.StableIdentifier,
		Attributes:       normalized.Attributes,
	}
	body, err := json.Marshal(doc)
	if err != nil {
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_contract", "directory gateway request could not be encoded")
	}
	if int64(len(body)) > c.maxRequestBytes {
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.invalid_request", "directory gateway request exceeds size limit")
	}
	target := c.gatewayBaseURL + LDAPGatewayAuthenticatePath
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_contract", "directory gateway request could not be built")
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", ldapGatewayUserAgent)
	if bearer != "" {
		httpReq.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if isFederationTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_timeout", "directory gateway request timed out")
		}
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_unavailable", "directory gateway request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return LDAPDirectoryAuthenticationResult{}, ldapGatewayHTTPError(resp.StatusCode)
	}
	limited := io.LimitReader(resp.Body, c.maxResponseBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		if isFederationTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_timeout", "directory gateway response timed out")
		}
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_contract", "directory gateway response could not be read")
	}
	if int64(len(raw)) > c.maxResponseBytes {
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_contract", "directory gateway response exceeded size limit")
	}
	return decodeLDAPGatewayResponse(raw, normalized.BindIdentity, normalized.GroupAllowlist, federationClockNow(c.now))
}

func decodeLDAPGatewayResponse(raw []byte, expectedBindIdentity string, groupAllowlist []string, now time.Time) (LDAPDirectoryAuthenticationResult, error) {
	var responseDoc ldapGatewayResponseDocument
	if err := decodeLDAPGatewayStrictJSON(raw, &responseDoc); err != nil {
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_contract", "directory gateway response contract failed")
	}
	if responseDoc.BindIdentity == nil || responseDoc.Subject == nil || responseDoc.DN == nil ||
		responseDoc.Email == nil || responseDoc.EmailVerified == nil || responseDoc.AccountStatus == nil {
		return LDAPDirectoryAuthenticationResult{}, federationErr("federation.provider_contract", "directory gateway response is missing required fields")
	}
	displayName := ""
	if responseDoc.DisplayName != nil {
		displayName = *responseDoc.DisplayName
	}
	result := LDAPDirectoryAuthenticationResult{
		BindIdentity:      *responseDoc.BindIdentity,
		Subject:           *responseDoc.Subject,
		DistinguishedName: *responseDoc.DN,
		Email:             *responseDoc.Email,
		EmailVerified:     *responseDoc.EmailVerified,
		DisplayName:       displayName,
		Groups:            append([]string(nil), responseDoc.Groups...),
		AccountStatus:     *responseDoc.AccountStatus,
		AuthenticatedAt:   now.UTC(),
	}
	return validateLDAPDirectoryAuthenticationResult(result, expectedBindIdentity, groupAllowlist)
}
