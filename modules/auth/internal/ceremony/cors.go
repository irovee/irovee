package ceremony

// Wave-5 CORS origin policy. Allowed browser origins are evaluated
// exactly: no wildcard widening, no suffix/subdomain matching, no origin
// normalization shortcuts beyond scheme/host case and trailing slash.
// Dynamic origins come from enabled OAuth clients (redirect URI origins,
// latest client_settings origin lists, and client_web_origins rows).
// Per-client evaluation fails closed when the client is missing,
// disabled, ambiguous, or its settings are unreadable.

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

const defaultCORSOriginCacheTTL = time.Minute

var (
	ErrCORSClientMissing   = errors.New("ceremony: cors client is missing")
	ErrCORSClientAmbiguous = errors.New("ceremony: cors client is ambiguous")
	ErrCORSClientDisabled  = errors.New("ceremony: cors client is disabled")
	ErrCORSOriginInvalid   = errors.New("ceremony: cors origin is invalid")
	ErrCORSSettingsInvalid = errors.New("ceremony: cors client settings are invalid")
)

// CORSOriginRepository is the persistence port for the CORS policy. The
// store-backed implementation is wired by NewCORSOriginPolicy; tests may
// inject a fake to exercise ambiguity or lookup failures without SQL.
type CORSOriginRepository interface {
	ListAllowedBrowserOrigins(ctx context.Context) ([]string, error)
	LookupCORSClient(ctx context.Context, clientID string) (*store.CORSClient, error)
}

type storeCORSOriginRepository struct{ st *store.Store }

func (r storeCORSOriginRepository) ListAllowedBrowserOrigins(ctx context.Context) ([]string, error) {
	return r.st.ListCORSAllowedBrowserOrigins(ctx, r.st.Pool())
}

func (r storeCORSOriginRepository) LookupCORSClient(ctx context.Context, clientID string) (*store.CORSClient, error) {
	return r.st.LookupCORSClient(ctx, r.st.Pool(), clientID)
}

type CORSOriginPolicy struct {
	repo         CORSOriginRepository
	static       []string
	staticSet    map[string]struct{}
	cacheTTL     time.Duration
	now          func() time.Time
	mu           sync.RWMutex
	cached       map[string]struct{}
	cacheExpires time.Time
}

func NewCORSOriginPolicy(st *store.Store, staticOrigins []string, cacheTTL time.Duration) *CORSOriginPolicy {
	var repo CORSOriginRepository
	if st != nil {
		repo = storeCORSOriginRepository{st: st}
	}
	return NewCORSOriginPolicyWithRepo(repo, staticOrigins, cacheTTL)
}

func NewCORSOriginPolicyWithRepo(repo CORSOriginRepository, staticOrigins []string, cacheTTL time.Duration) *CORSOriginPolicy {
	normalizedStatic := normalizeBrowserOrigins(staticOrigins)
	staticSet := make(map[string]struct{}, len(normalizedStatic))
	for _, origin := range normalizedStatic {
		staticSet[origin] = struct{}{}
	}
	if cacheTTL <= 0 {
		cacheTTL = defaultCORSOriginCacheTTL
	}
	return &CORSOriginPolicy{
		repo: repo, static: normalizedStatic, staticSet: staticSet,
		cacheTTL: cacheTTL, now: func() time.Time { return time.Now().UTC() },
	}
}

// InvalidateCache clears the cached dynamic origin snapshot.
func (p *CORSOriginPolicy) InvalidateCache() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.cached = nil
	p.cacheExpires = time.Time{}
	p.mu.Unlock()
}

// IsAllowed evaluates a browser origin against static + dynamic exact
// allowlists. Any repository error fails closed (deny).
func (p *CORSOriginPolicy) IsAllowed(ctx context.Context, origin string) bool {
	if p == nil {
		return false
	}
	normalized, ok := NormalizeBrowserOrigin(origin)
	if !ok {
		return false
	}
	allowed, err := p.allowedOrigins(ctx)
	if err != nil {
		return false
	}
	_, ok = allowed[normalized]
	return ok
}

// AllowedOrigins returns the normalized snapshot of static + dynamic
// allowed origins. Used by tests and diagnostics; wildcard entries are
// discarded and never widen access.
func (p *CORSOriginPolicy) AllowedOrigins(ctx context.Context) ([]string, error) {
	if p == nil {
		return nil, nil
	}
	allowed, err := p.allowedOrigins(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(allowed))
	for origin := range allowed {
		out = append(out, origin)
	}
	return out, nil
}

func (p *CORSOriginPolicy) allowedOrigins(ctx context.Context) (map[string]struct{}, error) {
	now := p.now()
	p.mu.RLock()
	if p.cached != nil && now.Before(p.cacheExpires) {
		cached := p.cached
		p.mu.RUnlock()
		return cached, nil
	}
	p.mu.RUnlock()

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cached != nil && now.Before(p.cacheExpires) {
		return p.cached, nil
	}
	allowed := make(map[string]struct{}, len(p.static))
	for _, origin := range p.static {
		allowed[origin] = struct{}{}
	}
	if p.repo != nil {
		dynamic, err := p.repo.ListAllowedBrowserOrigins(ctx)
		if err != nil {
			return nil, err
		}
		for _, origin := range normalizeBrowserOrigins(dynamic) {
			allowed[origin] = struct{}{}
		}
	}
	p.cached = allowed
	p.cacheExpires = now.Add(p.cacheTTL)
	return allowed, nil
}

// EvaluateClient evaluates an origin against one client's exact allowed
// origins (static + redirect URI origins + latest client_settings origin
// lists + client_web_origins). Missing, disabled, ambiguous clients and
// malformed settings fail closed with an error and denied result.
func (p *CORSOriginPolicy) EvaluateClient(ctx context.Context, clientID, origin string) (bool, error) {
	normalized, ok := NormalizeBrowserOrigin(origin)
	if !ok {
		return false, ErrCORSOriginInvalid
	}
	clientID = strings.TrimSpace(clientID)
	if clientID == "" || p == nil || p.repo == nil {
		return false, ErrCORSClientMissing
	}
	client, err := p.repo.LookupCORSClient(ctx, clientID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrCORSClientMissing):
			return false, ErrCORSClientMissing
		case errors.Is(err, store.ErrCORSClientAmbiguous):
			return false, ErrCORSClientAmbiguous
		case errors.Is(err, store.ErrCORSClientDisabled):
			return false, ErrCORSClientDisabled
		default:
			return false, err
		}
	}
	if client == nil {
		return false, ErrCORSClientMissing
	}
	if client.Disabled || client.Status == "disabled" || client.Status == "archived" {
		return false, ErrCORSClientDisabled
	}
	allowed := make(map[string]struct{}, len(p.static)+8)
	for origin := range p.staticSet {
		allowed[origin] = struct{}{}
	}
	settingsOrigins, settingsErr := parseCORSSettingsOrigins(client.SettingsJSON)
	if settingsErr != nil {
		return false, ErrCORSSettingsInvalid
	}
	for _, candidate := range settingsOrigins {
		if norm, ok := NormalizeBrowserOrigin(candidate); ok {
			allowed[norm] = struct{}{}
		}
	}
	for _, candidate := range client.WebOrigins {
		if norm, ok := NormalizeBrowserOrigin(candidate); ok {
			allowed[norm] = struct{}{}
		}
	}
	for _, candidate := range originsFromRedirectURIList(client.RedirectURIs) {
		allowed[candidate] = struct{}{}
	}
	_, allowedExact := allowed[normalized]
	return allowedExact, nil
}

func normalizeBrowserOrigins(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		normalized, ok := NormalizeBrowserOrigin(item)
		if !ok {
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	return out
}

// NormalizeBrowserOrigin canonicalizes a browser origin to
// scheme://host[:port]. Wildcards ("*" or any "*" pattern), "null", paths,
// queries, fragments, and userinfo are rejected.
func NormalizeBrowserOrigin(origin string) (string, bool) {
	origin = strings.TrimSpace(origin)
	if origin == "" || origin == "null" || strings.Contains(origin, "*") {
		return "", false
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.User != nil {
		return "", false
	}
	if parsed.Path != "" && parsed.Path != "/" {
		return "", false
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", false
	}
	scheme := strings.ToLower(parsed.Scheme)
	host := strings.ToLower(parsed.Host)
	if scheme == "" || host == "" {
		return "", false
	}
	return scheme + "://" + host, true
}

func parseCORSSettingsOrigins(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var settings map[string]any
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return nil, err
	}
	keys := []string{"allowed_origins", "allowed_web_origins", "web_origins"}
	out := make([]string, 0)
	for _, key := range keys {
		value, ok := settings[key]
		if !ok {
			continue
		}
		switch typed := value.(type) {
		case []any:
			for _, item := range typed {
				if str, ok := item.(string); ok {
					out = append(out, str)
				}
			}
		case []string:
			out = append(out, typed...)
		case string:
			for _, item := range strings.Split(typed, ",") {
				out = append(out, strings.TrimSpace(item))
			}
		}
	}
	return out, nil
}

func originsFromRedirectURIList(raw string) []string {
	out := make([]string, 0)
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		parsed, err := url.Parse(item)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			continue
		}
		if normalized, ok := NormalizeBrowserOrigin(parsed.Scheme + "://" + parsed.Host); ok {
			out = append(out, normalized)
		}
	}
	return out
}
