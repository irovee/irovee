package providers

// DNS resolver adapter implementing BrandingDNSResolver and
// TenantDomainResolver. Real lookups use net.Resolver with per-call timeout
// and context propagation; tests inject a DNSBackend so no DNS queries occur.
// CNAME chains from injected backends are followed hop-by-hop with loop and
// max-hop protection. net.Resolver.LookupCNAME already returns the canonical
// end of a chain, so the built-in backend is marked FullCNAMEChain.

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

var (
	_ ceremony.BrandingDNSResolver  = (*DNSResolver)(nil)
	_ ceremony.TenantDomainResolver = (*DNSResolver)(nil)
)

const dnsProvider = "dns"

// DNSBackend is the injectable lookup surface used by DNSResolver.
type DNSBackend interface {
	LookupTXT(ctx context.Context, name string) ([]string, error)
	LookupCNAME(ctx context.Context, name string) (string, error)
	LookupHost(ctx context.Context, name string) ([]string, error)
}

// fullChainBackend is an optional marker for backends whose LookupCNAME
// already resolves the full CNAME chain (such as net.Resolver).
type fullChainBackend interface {
	FullCNAMEChain() bool
}

type netDNSBackend struct {
	resolver *net.Resolver
}

func (b *netDNSBackend) LookupTXT(ctx context.Context, name string) ([]string, error) {
	return b.resolver.LookupTXT(ctx, name)
}

func (b *netDNSBackend) LookupCNAME(ctx context.Context, name string) (string, error) {
	return b.resolver.LookupCNAME(ctx, name)
}

func (b *netDNSBackend) LookupHost(ctx context.Context, name string) ([]string, error) {
	return b.resolver.LookupHost(ctx, name)
}

func (b *netDNSBackend) FullCNAMEChain() bool { return true }

type DNSResolver struct {
	backend DNSBackend
	timeout time.Duration
	maxHops int
}

func normalizeDNSServers(servers []string) ([]string, error) {
	if len(servers) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(servers))
	for _, raw := range servers {
		server := strings.TrimSpace(raw)
		if server == "" {
			continue
		}
		if strings.ContainsAny(server, " \t\r\n/\\") {
			return nil, configError(dnsProvider, "dns server is invalid", nil)
		}
		host, port, err := net.SplitHostPort(server)
		if err != nil {
			host = strings.TrimPrefix(strings.TrimSuffix(server, "]"), "[")
			port = "53"
			server = net.JoinHostPort(host, port)
		}
		host = strings.TrimPrefix(strings.TrimSuffix(host, "]"), "[")
		if host == "" {
			return nil, configError(dnsProvider, "dns server host is required", nil)
		}
		portNum, err := strconv.Atoi(port)
		if err != nil || portNum < 1 || portNum > 65535 {
			return nil, configError(dnsProvider, "dns server port is invalid", err)
		}
		server = net.JoinHostPort(host, strconv.Itoa(portNum))
		out = append(out, server)
	}
	return out, nil
}

func newNetDNSBackend(servers []string) (DNSBackend, error) {
	normalized, err := normalizeDNSServers(servers)
	if err != nil {
		return nil, err
	}
	if len(normalized) == 0 {
		return &netDNSBackend{resolver: net.DefaultResolver}, nil
	}
	var next atomic.Uint64
	dialer := &net.Dialer{}
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			index := next.Add(1) - 1
			server := normalized[index%uint64(len(normalized))]
			return dialer.DialContext(ctx, network, server)
		},
	}
	return &netDNSBackend{resolver: resolver}, nil
}

func normalizeDNSConfig(cfg DNSResolverConfig) (DNSResolverConfig, error) {
	timeout, err := normalizeTimeout(cfg.Timeout, defaultDNSTimeout, dnsProvider)
	if err != nil {
		return DNSResolverConfig{}, err
	}
	if cfg.MaxCNAMEHops < 0 {
		return DNSResolverConfig{}, configError(dnsProvider, "max cname hops must not be negative", nil)
	}
	maxHops := cfg.MaxCNAMEHops
	if maxHops == 0 {
		maxHops = defaultMaxCNAMEHops
	}
	servers, err := normalizeDNSServers(cfg.Servers)
	if err != nil {
		return DNSResolverConfig{}, err
	}
	cfg.Timeout = timeout
	cfg.MaxCNAMEHops = maxHops
	cfg.Servers = servers
	return cfg, nil
}

// NewDNSResolver builds a resolver using a real net.Resolver backend (or
// cfg.Backend when injected) without performing any lookup.
func NewDNSResolver(cfg DNSResolverConfig) (*DNSResolver, error) {
	return newDNSResolver(cfg, nil)
}

// NewDNSResolverWithBackend builds a resolver with an explicit lookup backend
// for unit tests or custom resolvers.
func NewDNSResolverWithBackend(cfg DNSResolverConfig, backend DNSBackend) (*DNSResolver, error) {
	return newDNSResolver(cfg, backend)
}

func newDNSResolver(cfg DNSResolverConfig, override DNSBackend) (*DNSResolver, error) {
	normalized, err := normalizeDNSConfig(cfg)
	if err != nil {
		return nil, err
	}
	backend := override
	if backend == nil {
		backend = normalized.Backend
	}
	if backend == nil {
		backend, err = newNetDNSBackend(normalized.Servers)
		if err != nil {
			return nil, err
		}
	}
	return &DNSResolver{backend: backend, timeout: normalized.Timeout, maxHops: normalized.MaxCNAMEHops}, nil
}

func normalizeLookupName(operation, name string) (string, error) {
	raw := strings.TrimSpace(name)
	raw = strings.TrimSuffix(raw, ".")
	if raw == "" || len(raw) > 253 {
		return "", validationError(dnsProvider, operation, "dns name is invalid", nil)
	}
	if strings.HasPrefix(raw, ".") || strings.HasSuffix(raw, ".") || strings.Contains(raw, "..") {
		return "", validationError(dnsProvider, operation, "dns name is invalid", nil)
	}
	labels := strings.Split(raw, ".")
	for _, label := range labels {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", validationError(dnsProvider, operation, "dns name is invalid", nil)
		}
		for _, r := range label {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
				continue
			}
			return "", validationError(dnsProvider, operation, "dns name is invalid", nil)
		}
	}
	return strings.ToLower(raw), nil
}

func (r *DNSResolver) dnsError(parent, requestCtx context.Context, operation, name string, err error) *ProviderError {
	kind, retryable, cause := classifyDNSError(parent, requestCtx, err)
	return &ProviderError{
		Provider:  dnsProvider,
		Operation: operation,
		Kind:      kind,
		Retryable: retryable,
		Message:   "dns lookup failed",
		Err:       cause,
	}
}

func (r *DNSResolver) LookupTXT(ctx context.Context, name string) ([]string, error) {
	const op = "LookupTXT"
	if ctx == nil {
		ctx = context.Background()
	}
	lookupName, err := normalizeLookupName(op, name)
	if err != nil {
		return nil, err
	}
	requestCtx, cancel := withRequestTimeout(ctx, r.timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, r.dnsError(ctx, requestCtx, op, lookupName, err)
	}
	records, lookupErr := r.backend.LookupTXT(requestCtx, lookupName)
	if lookupErr != nil {
		return nil, r.dnsError(ctx, requestCtx, op, lookupName, lookupErr)
	}
	return append([]string(nil), records...), nil
}

func (r *DNSResolver) LookupHost(ctx context.Context, name string) ([]string, error) {
	const op = "LookupHost"
	if ctx == nil {
		ctx = context.Background()
	}
	lookupName, err := normalizeLookupName(op, name)
	if err != nil {
		return nil, err
	}
	requestCtx, cancel := withRequestTimeout(ctx, r.timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, r.dnsError(ctx, requestCtx, op, lookupName, err)
	}
	addresses, lookupErr := r.backend.LookupHost(requestCtx, lookupName)
	if lookupErr != nil {
		return nil, r.dnsError(ctx, requestCtx, op, lookupName, lookupErr)
	}
	return append([]string(nil), addresses...), nil
}

func (r *DNSResolver) LookupCNAME(ctx context.Context, host string) (string, error) {
	const op = "LookupCNAME"
	if ctx == nil {
		ctx = context.Background()
	}
	lookupName, err := normalizeLookupName(op, host)
	if err != nil {
		return "", err
	}
	requestCtx, cancel := withRequestTimeout(ctx, r.timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return "", r.dnsError(ctx, requestCtx, op, lookupName, err)
	}
	if full, ok := r.backend.(fullChainBackend); ok && full.FullCNAMEChain() {
		next, lookupErr := r.backend.LookupCNAME(requestCtx, lookupName)
		if lookupErr != nil {
			return "", r.dnsError(ctx, requestCtx, op, lookupName, lookupErr)
		}
		normalized, normErr := normalizeCNAMEValue(next)
		if normErr != nil {
			return "", normErr
		}
		return normalized, nil
	}
	current := lookupName
	seen := map[string]struct{}{current: {}}
	hops := 0
	for {
		if err := requestCtx.Err(); err != nil {
			return "", r.dnsError(ctx, requestCtx, op, current, err)
		}
		nextRaw, lookupErr := r.backend.LookupCNAME(requestCtx, current)
		if lookupErr != nil {
			return "", r.dnsError(ctx, requestCtx, op, current, lookupErr)
		}
		next, normErr := normalizeCNAMEValue(nextRaw)
		if normErr != nil {
			return "", normErr
		}
		if next == current {
			return current, nil
		}
		if _, exists := seen[next]; exists {
			return "", providerError(dnsProvider, op, KindDNSCNAMELoop, "dns cname chain contains a loop", ErrDNSCNAMELoop)
		}
		hops++
		if hops > r.maxHops {
			return "", providerError(dnsProvider, op, KindDNSCNAMEChainTooLong, "dns cname chain exceeds maximum hops", ErrDNSCNAMEChainTooLong)
		}
		seen[next] = struct{}{}
		current = next
	}
}

func normalizeCNAMEValue(value string) (string, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return "", providerError(dnsProvider, "LookupCNAME", KindProtocol, "resolver returned an empty cname", errors.New("empty cname"))
	}
	normalized, err := normalizeLookupName("LookupCNAME", raw)
	if err != nil {
		return "", err
	}
	return normalized, nil
}
