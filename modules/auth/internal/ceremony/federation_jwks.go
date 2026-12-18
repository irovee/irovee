package ceremony

// Strict provider JWKS fetching/parsing/caching for federation ID-token
// verification. Only RS256 (RSA >= 2048 bits) and ES256 (P-256) verification
// keys are accepted. Duplicate kids, weak/garbled keys, mismatched key types,
// malformed documents, redirects, oversized bodies, and timeouts fail closed.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

type federationVerificationKey struct {
	kid    string
	alg    string
	kty    string
	public any
}

type federationJWKDocument struct {
	Keys []federationJWKEntry `json:"keys"`
}

type federationJWKEntry struct {
	Kty    string   `json:"kty"`
	Use    string   `json:"use"`
	KeyOps []string `json:"key_ops"`
	Alg    string   `json:"alg"`
	Kid    string   `json:"kid"`
	N      string   `json:"n"`
	E      string   `json:"e"`
	Crv    string   `json:"crv"`
	X      string   `json:"x"`
	Y      string   `json:"y"`
}

func parseFederationJWKS(raw []byte) (map[string]federationVerificationKey, error) {
	var doc federationJWKDocument
	if err := decodeFederationStrictJSONObject(raw, &doc); err != nil {
		return nil, federationErrCause("federation.provider_contract", "provider jwks response contract failed", err)
	}
	if len(doc.Keys) == 0 {
		return nil, federationErr("federation.provider_contract", "provider jwks response has no keys")
	}
	keys := make(map[string]federationVerificationKey, len(doc.Keys))
	seenKids := make(map[string]struct{}, len(doc.Keys))
	for _, entry := range doc.Keys {
		kid := entry.Kid
		if strings.TrimSpace(kid) == "" {
			return nil, federationErr("federation.provider_contract", "provider jwks key is missing kid")
		}
		if _, duplicate := seenKids[kid]; duplicate {
			return nil, federationErr("federation.provider_contract", "provider jwks contains a duplicate kid")
		}
		seenKids[kid] = struct{}{}
		use := strings.TrimSpace(entry.Use)
		if use != "" && use != "sig" {
			continue
		}
		if len(entry.KeyOps) > 0 {
			verifyAllowed := false
			for _, op := range entry.KeyOps {
				if strings.TrimSpace(op) == "verify" {
					verifyAllowed = true
					break
				}
			}
			if !verifyAllowed {
				continue
			}
		}
		kty := strings.TrimSpace(entry.Kty)
		alg := strings.TrimSpace(entry.Alg)
		if alg != "" && alg != "RS256" && alg != "ES256" {
			// Keys restricted to algorithms outside the allowlist are not
			// usable, but do not poison otherwise valid JWKS documents.
			continue
		}
		switch kty {
		case "RSA":
			if alg != "" && alg != "RS256" {
				return nil, federationErr("federation.provider_contract", "provider jwks key type and algorithm do not match")
			}
			pub, err := parseFederationRSAJWK(entry)
			if err != nil {
				return nil, err
			}
			keys[kid] = federationVerificationKey{kid: kid, alg: alg, kty: "RSA", public: pub}
		case "EC":
			if alg != "" && alg != "ES256" {
				return nil, federationErr("federation.provider_contract", "provider jwks key type and algorithm do not match")
			}
			pub, err := parseFederationECJWK(entry)
			if err != nil {
				return nil, err
			}
			keys[kid] = federationVerificationKey{kid: kid, alg: alg, kty: "EC", public: pub}
		default:
			if alg == "RS256" || alg == "ES256" {
				return nil, federationErr("federation.provider_contract", "provider jwks key type and algorithm do not match")
			}
			// Unsupported key types (for example encryption or EdDSA keys)
			// are ignored; tokens referencing them still fail closed.
		}
	}
	if len(keys) == 0 {
		return nil, federationErr("federation.provider_contract", "provider jwks response has no supported signing keys")
	}
	return keys, nil
}

func parseFederationRSAJWK(entry federationJWKEntry) (*rsa.PublicKey, error) {
	if strings.TrimSpace(entry.N) == "" || strings.TrimSpace(entry.E) == "" {
		return nil, federationErr("federation.provider_contract", "provider jwks RSA key is incomplete")
	}
	if strings.TrimSpace(entry.Crv) != "" || strings.TrimSpace(entry.X) != "" || strings.TrimSpace(entry.Y) != "" {
		return nil, federationErr("federation.provider_contract", "provider jwks RSA key shape is invalid")
	}
	nBytes, err := decodeFederationBase64URLStrict(entry.N)
	if err != nil {
		return nil, federationErrCause("federation.provider_contract", "provider jwks RSA modulus is invalid", err)
	}
	eBytes, err := decodeFederationBase64URLStrict(entry.E)
	if err != nil {
		return nil, federationErrCause("federation.provider_contract", "provider jwks RSA exponent is invalid", err)
	}
	n := new(big.Int).SetBytes(nBytes)
	if n.Sign() <= 0 || n.BitLen() < 2048 || n.Bit(0) == 0 {
		return nil, federationErr("federation.provider_contract", "provider jwks RSA key is weak or invalid")
	}
	eBig := new(big.Int).SetBytes(eBytes)
	if !eBig.IsInt64() {
		return nil, federationErr("federation.provider_contract", "provider jwks RSA exponent is invalid")
	}
	e := eBig.Int64()
	if e < 3 || e%2 == 0 || e > (1<<31-1) {
		return nil, federationErr("federation.provider_contract", "provider jwks RSA exponent is invalid")
	}
	return &rsa.PublicKey{N: n, E: int(e)}, nil
}

func parseFederationECJWK(entry federationJWKEntry) (*ecdsa.PublicKey, error) {
	if strings.TrimSpace(entry.Crv) != "P-256" {
		return nil, federationErr("federation.provider_contract", "provider jwks EC curve is not supported")
	}
	if strings.TrimSpace(entry.N) != "" || strings.TrimSpace(entry.E) != "" {
		return nil, federationErr("federation.provider_contract", "provider jwks EC key shape is invalid")
	}
	xBytes, err := decodeFederationBase64URLStrict(entry.X)
	if err != nil {
		return nil, federationErrCause("federation.provider_contract", "provider jwks EC x coordinate is invalid", err)
	}
	yBytes, err := decodeFederationBase64URLStrict(entry.Y)
	if err != nil {
		return nil, federationErrCause("federation.provider_contract", "provider jwks EC y coordinate is invalid", err)
	}
	if len(xBytes) != 32 || len(yBytes) != 32 {
		return nil, federationErr("federation.provider_contract", "provider jwks EC coordinates are invalid")
	}
	x := new(big.Int).SetBytes(xBytes)
	y := new(big.Int).SetBytes(yBytes)
	curve := elliptic.P256()
	if x.Sign() <= 0 || y.Sign() <= 0 || !curve.IsOnCurve(x, y) {
		return nil, federationErr("federation.provider_contract", "provider jwks EC point is invalid")
	}
	return &ecdsa.PublicKey{Curve: curve, X: x, Y: y}, nil
}

type federationJWKSCacheConfig struct {
	ttl   time.Duration
	now   func() time.Time
	fetch func(ctx context.Context, jwksURI string) ([]byte, error)
}

type federationJWKSCache struct {
	mu      sync.Mutex
	entries map[string]*federationJWKSCacheEntry
	ttl     time.Duration
	now     func() time.Time
	fetch   func(ctx context.Context, jwksURI string) ([]byte, error)
}

type federationJWKSCacheEntry struct {
	mu        sync.Mutex
	keys      map[string]federationVerificationKey
	loaded    bool
	expiresAt time.Time
}

func newFederationJWKSCache(cfg federationJWKSCacheConfig) *federationJWKSCache {
	now := cfg.now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	ttl := cfg.ttl
	if ttl <= 0 {
		ttl = defaultFederationJWKSCacheTTL
	}
	return &federationJWKSCache{
		entries: map[string]*federationJWKSCacheEntry{},
		ttl:     ttl, now: now, fetch: cfg.fetch,
	}
}

func (c *federationJWKSCache) keysFor(ctx context.Context, jwksURI string, forceRefresh bool) (map[string]federationVerificationKey, error) {
	if c == nil || c.fetch == nil {
		return nil, federationErr("federation.misconfigured", "provider jwks fetcher is not configured")
	}
	uri := strings.TrimSpace(jwksURI)
	if uri == "" {
		return nil, federationErr("federation.misconfigured", "provider jwks URI is not configured")
	}
	if err := validateFederationProviderURL(uri); err != nil {
		return nil, federationErrCause("federation.misconfigured", "provider jwks URL is invalid", err)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	c.mu.Lock()
	entry := c.entries[uri]
	if entry == nil {
		entry = &federationJWKSCacheEntry{}
		c.entries[uri] = entry
	}
	c.mu.Unlock()

	entry.mu.Lock()
	defer entry.mu.Unlock()
	now := federationClockNow(c.now)
	if !forceRefresh && entry.loaded && now.Before(entry.expiresAt) {
		return entry.keys, nil
	}
	raw, err := c.fetch(ctx, uri)
	if err != nil {
		return nil, err
	}
	keys, err := parseFederationJWKS(raw)
	if err != nil {
		return nil, err
	}
	entry.keys = keys
	entry.loaded = true
	entry.expiresAt = now.Add(c.ttl)
	return keys, nil
}

type federationJWKSHTTPFetcherConfig struct {
	timeout   time.Duration
	maxBytes  int64
	transport http.RoundTripper
	client    *http.Client
}

type federationJWKSHTTPFetcher struct {
	client   *http.Client
	maxBytes int64
}

func newFederationJWKSHTTPFetcher(cfg federationJWKSHTTPFetcherConfig) (*federationJWKSHTTPFetcher, error) {
	timeout := cfg.timeout
	if timeout <= 0 {
		timeout = defaultFederationProviderTimeout
	}
	maxBytes := cfg.maxBytes
	if maxBytes <= 0 {
		maxBytes = defaultFederationProviderMaxBytes
	}
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	if cfg.client != nil {
		cloned := *cfg.client
		cloned.Timeout = timeout
		cloned.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}
		client = &cloned
	}
	if cfg.transport != nil {
		client.Transport = cfg.transport
	}
	return &federationJWKSHTTPFetcher{client: client, maxBytes: maxBytes}, nil
}

func (f *federationJWKSHTTPFetcher) fetch(ctx context.Context, jwksURI string) ([]byte, error) {
	if err := validateFederationProviderURL(jwksURI); err != nil {
		return nil, federationErrCause("federation.misconfigured", "provider jwks URL is invalid", err)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURI, nil)
	if err != nil {
		return nil, federationErrCause("federation.provider_contract", "provider jwks request could not be built", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", federationProviderUserAgent)
	resp, err := f.client.Do(req)
	if err != nil {
		if isFederationTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, federationErrCause("federation.provider_timeout", "provider jwks request timed out", err)
		}
		return nil, federationErrCause("federation.provider_unavailable", "provider jwks request failed", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, federationProviderHTTPError(resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, f.maxBytes+1))
	if err != nil {
		if isFederationTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, federationErrCause("federation.provider_timeout", "provider jwks response timed out", err)
		}
		return nil, federationErrCause("federation.provider_contract", "provider jwks response could not be read", err)
	}
	if int64(len(raw)) > f.maxBytes {
		return nil, federationErr("federation.provider_contract", "provider jwks response exceeded size limit")
	}
	return raw, nil
}
