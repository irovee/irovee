package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
)

// HashIdentifier returns a deterministic, non-reversible identifier hash for
// rate-limit keying (emails, phone numbers, account identifiers). The raw PII
// is never returned or stored. Values are trimmed and lower-cased before
// hashing. When secret is non-empty HMAC-SHA256 is used; otherwise a domain
// separated SHA-256 digest is used.
func HashIdentifier(secret []byte, value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	const domain = "irovee.auth.ratelimit\x00"
	if len(secret) > 0 {
		mac := hmac.New(sha256.New, secret)
		_, _ = mac.Write([]byte(domain))
		_, _ = mac.Write([]byte(normalized))
		return hex.EncodeToString(mac.Sum(nil))
	}
	sum := sha256.Sum256([]byte(domain + normalized))
	return hex.EncodeToString(sum[:])
}

// IPExtractorConfig configures trusted-proxy client IP extraction.
//
// Security contract:
//   - TrustedProxies is an explicit list of CIDRs (or single IPs). An empty
//     list means no proxy is trusted and forwarding headers are ignored.
//   - TrustedHeaders is an explicit ordered list of header names (e.g.
//     "X-Forwarded-For", "X-Real-IP"). Headers are honored only when the
//     direct peer is inside TrustedProxies.
//   - Configuring TrustedHeaders without TrustedProxies fails closed at
//     construction.
type IPExtractorConfig struct {
	TrustedProxies []string
	TrustedHeaders []string
}

// IPExtractor resolves a request's client IP using an explicit trust policy.
type IPExtractor struct {
	trusted []netip.Prefix
	headers []string
}

// NewIPExtractor validates cfg fail-closed.
func NewIPExtractor(cfg IPExtractorConfig) (*IPExtractor, error) {
	extractor := &IPExtractor{}
	for _, raw := range cfg.TrustedProxies {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return nil, errors.New("security: trusted proxy entry must not be empty")
		}
		var prefix netip.Prefix
		var err error
		if strings.Contains(raw, "/") {
			prefix, err = netip.ParsePrefix(raw)
			if err != nil {
				return nil, fmt.Errorf("security: invalid trusted proxy CIDR %q: %w", raw, err)
			}
		} else {
			addr, parseErr := netip.ParseAddr(raw)
			if parseErr != nil {
				return nil, fmt.Errorf("security: invalid trusted proxy IP %q: %w", raw, parseErr)
			}
			addr = addr.Unmap().WithZone("")
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		if prefix.Addr().Is4In6() {
			unmapped := prefix.Addr().Unmap()
			bits := prefix.Bits() - 96
			if bits < 0 {
				bits = 0
			}
			prefix = netip.PrefixFrom(unmapped, bits)
		}
		if prefix.IsValid() {
			extractor.trusted = append(extractor.trusted, prefix)
		}
	}
	if len(cfg.TrustedHeaders) > 0 && len(extractor.trusted) == 0 {
		return nil, errors.New("security: TrustedHeaders requires at least one TrustedProxies entry")
	}
	seenHeaders := make(map[string]struct{}, len(cfg.TrustedHeaders))
	for _, raw := range cfg.TrustedHeaders {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			return nil, errors.New("security: trusted header name must not be empty")
		}
		if !validHeaderName(name) {
			return nil, fmt.Errorf("security: invalid trusted header name %q", raw)
		}
		if _, dup := seenHeaders[name]; dup {
			continue
		}
		seenHeaders[name] = struct{}{}
		extractor.headers = append(extractor.headers, name)
	}
	return extractor, nil
}

func strictIPExtractor() *IPExtractor {
	return &IPExtractor{}
}

// Extract returns the canonical client IP and true when one can be derived.
// On malformed input it fails closed to the direct peer address (never to an
// untrusted header value).
func (e *IPExtractor) Extract(r *http.Request) (netip.Addr, bool) {
	if r == nil {
		return netip.Addr{}, false
	}
	remote, ok := parseAddrToken(r.RemoteAddr, true)
	if !ok {
		return netip.Addr{}, false
	}
	remote = remote.Unmap()
	if e == nil || len(e.trusted) == 0 || len(e.headers) == 0 || !e.isTrusted(remote) {
		return remote, true
	}
	for _, header := range e.headers {
		raw := strings.TrimSpace(r.Header.Get(header))
		if raw == "" {
			continue
		}
		if header == "x-forwarded-for" {
			addr, ok := e.fromForwardedFor(raw, remote)
			if ok {
				return addr, true
			}
			return remote, true
		}
		addr, ok := parseAddrToken(raw, true)
		if !ok {
			return remote, true
		}
		addr = addr.Unmap()
		if e.isTrusted(addr) {
			// Header points at a trusted hop; keep looking at later configured
			// headers, else fall back to the direct peer.
			continue
		}
		return addr, true
	}
	return remote, true
}

// String returns the canonical client IP string, or "unknown" when no valid
// address can be derived. "unknown" still buckets under one shared limit so a
// missing RemoteAddr cannot bypass limits.
func (e *IPExtractor) String(r *http.Request) string {
	addr, ok := e.Extract(r)
	if !ok {
		return "unknown"
	}
	return addr.String()
}

func (e *IPExtractor) isTrusted(addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	addr = addr.Unmap().WithZone("")
	for _, prefix := range e.trusted {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// fromForwardedFor walks the X-Forwarded-For chain right-to-left, skipping
// trusted proxies, and returns the first untrusted address. Any malformed hop
// fails the whole chain closed (caller falls back to the direct peer).
func (e *IPExtractor) fromForwardedFor(raw string, remote netip.Addr) (netip.Addr, bool) {
	parts := strings.Split(raw, ",")
	var leftmost netip.Addr
	haveLeftmost := false
	for i := len(parts) - 1; i >= 0; i-- {
		token := strings.TrimSpace(parts[i])
		if token == "" {
			continue
		}
		addr, ok := parseAddrToken(token, true)
		if !ok {
			return netip.Addr{}, false
		}
		addr = addr.Unmap()
		// Walking right-to-left, each parsed hop is further left than the
		// previous one, so the final value is the leftmost hop if all are
		// trusted.
		leftmost = addr
		haveLeftmost = true
		if e.isTrusted(addr) {
			continue
		}
		return addr, true
	}
	if haveLeftmost {
		// Every hop is trusted; return the leftmost hop from the chain.
		return leftmost, true
	}
	return remote, true
}

// parseAddrToken parses an IP address, optionally with a port and/or brackets.
func parseAddrToken(raw string, allowPort bool) (netip.Addr, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return netip.Addr{}, false
	}
	s = strings.Trim(s, "\"")
	if addr, err := netip.ParseAddr(s); err == nil {
		return addr.WithZone(""), true
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
		if addr, err := netip.ParseAddr(inner); err == nil {
			return addr.WithZone(""), true
		}
	}
	if allowPort {
		if host, _, err := net.SplitHostPort(s); err == nil {
			host = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(host), "["), "]")
			if addr, parseErr := netip.ParseAddr(host); parseErr == nil {
				return addr.WithZone(""), true
			}
		}
	}
	return netip.Addr{}, false
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// DefaultClientIDExtractor derives a client_id without reading request bodies.
// It checks the query string "client_id" and HTTP Basic auth username (the
// standard OAuth token endpoint client authentication). Wiring can supply a
// custom extractor when clients send client_id in a form/JSON body.
func DefaultClientIDExtractor(r *http.Request) string {
	if r == nil {
		return ""
	}
	if v := strings.TrimSpace(r.URL.Query().Get("client_id")); v != "" {
		return v
	}
	if user, _, ok := r.BasicAuth(); ok {
		return strings.TrimSpace(user)
	}
	return ""
}

// KeyConfig resolves rate-limit key dimensions from a request.
type KeyConfig struct {
	IPExtractor                *IPExtractor
	ClientIDExtractor          func(*http.Request) string
	AccountIdentifierExtractor func(*http.Request) string
	HashSecret                 []byte
}

type keyResult struct {
	key        string
	dimensions map[Dimension]string
}

func (c KeyConfig) build(r *http.Request, route string, dims []Dimension) keyResult {
	extractor := c.IPExtractor
	if extractor == nil {
		extractor = strictIPExtractor()
	}
	clientIDFn := c.ClientIDExtractor
	if clientIDFn == nil {
		clientIDFn = DefaultClientIDExtractor
	}
	dimensions := make(map[Dimension]string, len(dims)+1)
	dimensions[DimensionRoute] = route
	var b strings.Builder
	writePart := func(name, value string) {
		b.WriteString(name)
		b.WriteByte('=')
		b.WriteString(strconv.Itoa(len(value)))
		b.WriteByte(':')
		b.WriteString(value)
		b.WriteByte('|')
	}
	writePart(string(DimensionRoute), route)
	for _, dim := range dims {
		if dim == DimensionRoute {
			continue
		}
		var value string
		switch dim {
		case DimensionIP:
			value = extractor.String(r)
			dimensions[DimensionIP] = value
		case DimensionClientID:
			raw := strings.TrimSpace(clientIDFn(r))
			if raw != "" {
				dimensions[DimensionClientID] = raw
			}
			// Bound stored key length and avoid user-controlled delimiters.
			value = HashIdentifier(c.HashSecret, "client_id\x00"+raw)
		case DimensionAccountHash:
			raw := ""
			if c.AccountIdentifierExtractor != nil {
				raw = strings.TrimSpace(c.AccountIdentifierExtractor(r))
			}
			if raw == "" {
				value = "none"
			} else {
				value = HashIdentifier(c.HashSecret, raw)
				dimensions[DimensionAccountHash] = value
			}
		}
		writePart(string(dim), value)
	}
	return keyResult{key: b.String(), dimensions: dimensions}
}
