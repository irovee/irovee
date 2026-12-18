package ceremony

// Strict fixed-shape HTTP implementation of the external federation
// provider port. The client:
//   - performs no network I/O at construction;
//   - disables redirect following and rejects non-200 responses;
//   - bounds response bodies and rejects trailing/unknown JSON fields;
//   - validates discovered/provider URLs (HTTPS, or HTTP on loopback only);
//   - redacts response payloads, credentials, and tokens from errors.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultFederationProviderTimeout  = 10 * time.Second
	defaultFederationProviderMaxBytes = 1 << 20
	federationProviderUserAgent       = "irovee-auth-federation/1"
)

// HTTPFederationProviderConfig configures the strict HTTP provider client.
type HTTPFederationProviderConfig struct {
	MetadataURL         string
	Timeout             time.Duration
	ClientID            string
	ClientSecret        string
	MaxResponseBytes    int64
	Transport           http.RoundTripper
	Issuer              string
	JWKSURI             string
	IDTokenClockSkew    time.Duration
	IDTokenJWKSCacheTTL time.Duration
	Now                 func() time.Time
	FetchJWKS           func(ctx context.Context, jwksURI string) ([]byte, error)
}

// HTTPFederationProviderClient implements FederationProviderPort.
type HTTPFederationProviderClient struct {
	httpClient       *http.Client
	metadataURL      string
	clientID         string
	clientSecret     string
	maxResponseBytes int64
	issuer           string
	jwksURI          string
	idTokenClockSkew time.Duration
	idTokenNow       func() time.Time
	jwks             *federationJWKSCache
}

// Compile-time port assertions.
var (
	_ FederationProviderDiscovery      = (*HTTPFederationProviderClient)(nil)
	_ FederationProviderTokenExchange  = (*HTTPFederationProviderClient)(nil)
	_ FederationProviderUserinfoClient = (*HTTPFederationProviderClient)(nil)
	_ FederationProviderPort           = (*HTTPFederationProviderClient)(nil)
)

// NewHTTPFederationProviderClient constructs the client without any network
// calls. Invalid configured metadata URL or negative limits fail closed.
func NewHTTPFederationProviderClient(cfg HTTPFederationProviderConfig) (*HTTPFederationProviderClient, error) {
	if cfg.Timeout < 0 {
		return nil, federationErr("federation.misconfigured", "provider timeout must not be negative")
	}
	if cfg.Timeout > MaxFederationProviderTimeout {
		return nil, federationErr("federation.misconfigured", "provider timeout exceeds bound")
	}
	if cfg.MaxResponseBytes < 0 {
		return nil, federationErr("federation.misconfigured", "provider max response bytes must not be negative")
	}
	if cfg.MaxResponseBytes > MaxFederationProviderMaxBytes {
		return nil, federationErr("federation.misconfigured", "provider max response bytes exceeds bound")
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultFederationProviderTimeout
	}
	maxBytes := cfg.MaxResponseBytes
	if maxBytes == 0 {
		maxBytes = defaultFederationProviderMaxBytes
	}
	metadataURL := strings.TrimSpace(cfg.MetadataURL)
	if metadataURL != "" {
		if err := validateFederationProviderURL(metadataURL); err != nil {
			return nil, federationErrCause("federation.misconfigured", "provider metadata URL is invalid", err)
		}
	}
	issuer := strings.TrimSpace(cfg.Issuer)
	if issuer != "" {
		if err := validateFederationProviderURL(issuer); err != nil {
			return nil, federationErrCause("federation.misconfigured", "provider issuer URL is invalid", err)
		}
	}
	jwksURI := strings.TrimSpace(cfg.JWKSURI)
	if jwksURI != "" {
		if err := validateFederationProviderURL(jwksURI); err != nil {
			return nil, federationErrCause("federation.misconfigured", "provider jwks URL is invalid", err)
		}
	}
	clockSkew := cfg.IDTokenClockSkew
	if clockSkew < 0 {
		return nil, federationErr("federation.misconfigured", "provider id_token clock skew must not be negative")
	}
	if clockSkew > maxFederationIDTokenClockSkew {
		return nil, federationErr("federation.misconfigured", "provider id_token clock skew exceeds bound")
	}
	if clockSkew == 0 {
		clockSkew = defaultFederationIDTokenClockSkew
	}
	cacheTTL := cfg.IDTokenJWKSCacheTTL
	if cacheTTL < 0 {
		return nil, federationErr("federation.misconfigured", "provider jwks cache TTL must not be negative")
	}
	if cacheTTL > MaxFederationJWKSCacheTTL {
		return nil, federationErr("federation.misconfigured", "provider jwks cache TTL exceeds bound")
	}
	if cacheTTL == 0 {
		cacheTTL = defaultFederationJWKSCacheTTL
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
	client := &HTTPFederationProviderClient{
		httpClient:       hc,
		metadataURL:      metadataURL,
		clientID:         strings.TrimSpace(cfg.ClientID),
		clientSecret:     strings.TrimSpace(cfg.ClientSecret),
		maxResponseBytes: maxBytes,
		issuer:           issuer,
		jwksURI:          jwksURI,
		idTokenClockSkew: clockSkew,
		idTokenNow:       now,
	}
	fetchJWKS := cfg.FetchJWKS
	if fetchJWKS == nil {
		fetchJWKS = func(ctx context.Context, uri string) ([]byte, error) {
			return client.doProviderRequest(ctx, http.MethodGet, uri, nil, "", "")
		}
	}
	client.jwks = newFederationJWKSCache(federationJWKSCacheConfig{
		ttl: cacheTTL, now: now, fetch: fetchJWKS,
	})
	return client, nil
}

func validateFederationProviderURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return errors.New("url is required")
	}
	if strings.ContainsAny(raw, "\r\n\t ") {
		return errors.New("url contains control or space characters")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("url is malformed")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return errors.New("url scheme must be https or http")
	}
	if u.Host == "" || u.Hostname() == "" {
		return errors.New("url host is required")
	}
	if u.User != nil {
		return errors.New("url must not carry user info")
	}
	if u.Fragment != "" {
		return errors.New("url must not carry a fragment")
	}
	if u.Scheme == "http" && !isFederationLoopbackHost(u.Hostname()) {
		return errors.New("http is allowed only for loopback hosts")
	}
	return nil
}

func isFederationLoopbackHost(host string) bool {
	host = strings.Trim(strings.ToLower(strings.TrimSpace(host)), "[]")
	if host == "localhost" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

// redacted http error: message never includes body bytes, credentials, tokens,
// or provider-supplied text.
func (c *HTTPFederationProviderClient) doProviderRequest(ctx context.Context, method, target string, body io.Reader, contentType, bearer string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, federationErrCause("federation.provider_contract", "provider request could not be built", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", federationProviderUserAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if isFederationTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, federationErrCause("federation.provider_timeout", "provider request timed out", err)
		}
		return nil, federationErrCause("federation.provider_unavailable", "provider request failed", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, federationProviderHTTPError(resp.StatusCode)
	}
	limited := io.LimitReader(resp.Body, c.maxResponseBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		if isFederationTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, federationErrCause("federation.provider_timeout", "provider response timed out", err)
		}
		return nil, federationErrCause("federation.provider_contract", "provider response could not be read", err)
	}
	if int64(len(raw)) > c.maxResponseBytes {
		return nil, federationErr("federation.provider_contract", "provider response exceeded size limit")
	}
	return raw, nil
}

func decodeFederationStrictJSON(raw []byte, dst any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("response must be a single json object")
	}
	if err := decodeFederationStrictJSONObject(trimmed, dst); err != nil {
		return fmt.Errorf("response json does not match fixed contract: %w", err)
	}
	return nil
}

type oidcDiscoveryDocument struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

// Discover fetches and strictly validates OIDC discovery metadata.
func (c *HTTPFederationProviderClient) Discover(ctx context.Context, metadataURL string) (FederationProviderMetadata, error) {
	target := strings.TrimSpace(metadataURL)
	if target == "" {
		target = c.metadataURL
	}
	if target == "" {
		return FederationProviderMetadata{}, federationErr("federation.misconfigured", "provider metadata URL is not configured")
	}
	if err := validateFederationProviderURL(target); err != nil {
		return FederationProviderMetadata{}, federationErrCause("federation.provider_contract", "provider metadata URL is invalid", err)
	}
	raw, err := c.doProviderRequest(ctx, http.MethodGet, target, nil, "", "")
	if err != nil {
		return FederationProviderMetadata{}, err
	}
	var doc oidcDiscoveryDocument
	if err := decodeFederationStrictJSON(raw, &doc); err != nil {
		return FederationProviderMetadata{}, federationErrCause("federation.provider_contract", "provider discovery response contract failed", err)
	}
	doc.Issuer = strings.TrimRight(strings.TrimSpace(doc.Issuer), "/")
	doc.AuthorizationEndpoint = strings.TrimSpace(doc.AuthorizationEndpoint)
	doc.TokenEndpoint = strings.TrimSpace(doc.TokenEndpoint)
	doc.UserinfoEndpoint = strings.TrimSpace(doc.UserinfoEndpoint)
	doc.JWKSURI = strings.TrimSpace(doc.JWKSURI)
	if doc.Issuer == "" || doc.AuthorizationEndpoint == "" || doc.TokenEndpoint == "" || doc.UserinfoEndpoint == "" {
		return FederationProviderMetadata{}, federationErr("federation.provider_contract", "provider discovery response is missing required endpoints")
	}
	for _, candidate := range []string{doc.Issuer, doc.AuthorizationEndpoint, doc.TokenEndpoint, doc.UserinfoEndpoint} {
		if err := validateFederationProviderURL(candidate); err != nil {
			return FederationProviderMetadata{}, federationErrCause("federation.provider_contract", "provider discovery endpoint is invalid", err)
		}
	}
	if doc.JWKSURI != "" {
		if err := validateFederationProviderURL(doc.JWKSURI); err != nil {
			return FederationProviderMetadata{}, federationErrCause("federation.provider_contract", "provider jwks endpoint is invalid", err)
		}
	}
	return FederationProviderMetadata{
		Issuer: doc.Issuer, AuthorizationEndpoint: doc.AuthorizationEndpoint,
		TokenEndpoint: doc.TokenEndpoint, UserinfoEndpoint: doc.UserinfoEndpoint,
		JWKSURI: doc.JWKSURI,
	}, nil
}

type federationTokenResponseDocument struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	IDToken      string `json:"id_token"`
	RefreshToken string `json:"refresh_token"`
}

// ExchangeCode performs a strict authorization-code exchange.
func (c *HTTPFederationProviderClient) ExchangeCode(ctx context.Context, req FederationProviderTokenRequest) (FederationProviderToken, error) {
	target := strings.TrimSpace(req.TokenURL)
	if target == "" {
		return FederationProviderToken{}, federationErr("federation.misconfigured", "provider token URL is not configured")
	}
	if err := validateFederationProviderURL(target); err != nil {
		return FederationProviderToken{}, federationErrCause("federation.provider_contract", "provider token URL is invalid", err)
	}
	clientID := strings.TrimSpace(req.ClientID)
	if clientID == "" {
		clientID = c.clientID
	}
	clientSecret := strings.TrimSpace(req.ClientSecret)
	if clientSecret == "" {
		clientSecret = c.clientSecret
	}
	code := strings.TrimSpace(req.Code)
	redirectURI := strings.TrimSpace(req.RedirectURI)
	expectedNonce := strings.TrimSpace(req.Nonce)
	if code == "" || redirectURI == "" || clientID == "" || clientSecret == "" || expectedNonce == "" {
		return FederationProviderToken{}, federationErr("federation.provider_contract", "provider token request is incomplete")
	}
	issuer := strings.TrimSpace(req.Issuer)
	if issuer == "" {
		issuer = c.issuer
	}
	if issuer == "" {
		return FederationProviderToken{}, federationErr("federation.misconfigured", "provider id_token issuer is not configured")
	}
	if err := validateFederationProviderURL(issuer); err != nil {
		return FederationProviderToken{}, federationErrCause("federation.provider_contract", "provider id_token issuer is invalid", err)
	}
	jwksURI := strings.TrimSpace(req.JWKSURI)
	if jwksURI == "" {
		jwksURI = c.jwksURI
	}
	if jwksURI == "" {
		return FederationProviderToken{}, federationErr("federation.misconfigured", "provider id_token jwks URI is not configured")
	}
	if err := validateFederationProviderURL(jwksURI); err != nil {
		return FederationProviderToken{}, federationErrCause("federation.provider_contract", "provider id_token jwks URL is invalid", err)
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	if verifier := strings.TrimSpace(req.CodeVerifier); verifier != "" {
		form.Set("code_verifier", verifier)
	}
	raw, err := c.doProviderRequest(ctx, http.MethodPost, target, strings.NewReader(form.Encode()),
		"application/x-www-form-urlencoded", "")
	if err != nil {
		return FederationProviderToken{}, err
	}
	var doc federationTokenResponseDocument
	if err := decodeFederationStrictJSON(raw, &doc); err != nil {
		return FederationProviderToken{}, federationErrCause("federation.provider_contract", "provider token response contract failed", err)
	}
	access := strings.TrimSpace(doc.AccessToken)
	tokenType := strings.TrimSpace(doc.TokenType)
	if access == "" || tokenType == "" {
		return FederationProviderToken{}, federationErr("federation.provider_contract", "provider token response is missing required fields")
	}
	if !strings.EqualFold(tokenType, "Bearer") {
		return FederationProviderToken{}, federationErr("federation.provider_contract", "provider token_type must be Bearer")
	}
	if doc.ExpiresIn < 0 {
		return FederationProviderToken{}, federationErr("federation.provider_contract", "provider token expires_in is invalid")
	}
	idToken := strings.TrimSpace(doc.IDToken)
	if idToken == "" {
		return FederationProviderToken{}, federationErr("federation.provider_contract", "provider token response is missing id_token")
	}
	claims, err := verifyFederationIDToken(ctx, c.jwks, idToken, federationIDTokenExpectations{
		Issuer: issuer, ClientID: clientID, JWKSURI: jwksURI,
		Nonce: expectedNonce, RequireNonce: true,
		RequireVerifiedEmail: req.RequireVerifiedEmail,
	}, c.idTokenNow, c.idTokenClockSkew)
	if err != nil {
		return FederationProviderToken{}, err
	}
	return FederationProviderToken{
		AccessToken: access, TokenType: tokenType, ExpiresIn: doc.ExpiresIn,
		Scope: strings.TrimSpace(doc.Scope), IDToken: idToken,
		IDTokenClaims: &claims,
		RefreshToken:  strings.TrimSpace(doc.RefreshToken),
	}, nil
}

type federationUserinfoDocument struct {
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified *bool  `json:"email_verified"`
	Name          string `json:"name"`
}

// FetchUserinfo fetches strict fixed-shape userinfo claims.
func (c *HTTPFederationProviderClient) FetchUserinfo(ctx context.Context, req FederationProviderUserinfoRequest) (FederationProviderUserinfo, error) {
	target := strings.TrimSpace(req.UserinfoURL)
	accessToken := strings.TrimSpace(req.AccessToken)
	if target == "" || accessToken == "" {
		return FederationProviderUserinfo{}, federationErr("federation.provider_contract", "provider userinfo request is incomplete")
	}
	if err := validateFederationProviderURL(target); err != nil {
		return FederationProviderUserinfo{}, federationErrCause("federation.provider_contract", "provider userinfo URL is invalid", err)
	}
	raw, err := c.doProviderRequest(ctx, http.MethodGet, target, nil, "", accessToken)
	if err != nil {
		return FederationProviderUserinfo{}, err
	}
	var doc federationUserinfoDocument
	if err := decodeFederationStrictJSON(raw, &doc); err != nil {
		return FederationProviderUserinfo{}, federationErrCause("federation.provider_contract", "provider userinfo response contract failed", err)
	}
	subject := strings.TrimSpace(doc.Subject)
	email := strings.TrimSpace(doc.Email)
	if subject == "" || email == "" || doc.EmailVerified == nil {
		return FederationProviderUserinfo{}, federationErr("federation.provider_contract", "provider userinfo response is missing required claims")
	}
	return FederationProviderUserinfo{
		Subject: subject, Email: email, EmailVerified: *doc.EmailVerified,
		Name: strings.TrimSpace(doc.Name),
	}, nil
}
