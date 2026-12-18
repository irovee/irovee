package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

// HookDecision is the outcome of a KeyHook evaluation.
type HookDecision int

const (
	// HookPass defers to the configured limiter.
	HookPass HookDecision = iota
	// HookAllow bypasses the limiter for this request (still recorded as a
	// request in metrics).
	HookAllow
	// HookDeny rejects the request with 429 and Retry-After.
	HookDeny
)

// HookResult carries a hook decision and optional RetryAfter for HookDeny.
type HookResult struct {
	Decision   HookDecision
	RetryAfter time.Duration
}

// HookRequest is the per-request input to a KeyHook. Key is the composed
// rate-limit key; Dimensions contains resolved dimension values (account
// identifiers are always hashed, never raw). Hooks are trusted in-process code
// and must not log Key or Dimensions.
type HookRequest struct {
	Route      string
	Method     string
	Path       string
	Key        string
	Policy     Policy
	Dimensions map[Dimension]string
}

// KeyHook allows or denies individual keys before the limiter runs.
type KeyHook interface {
	Evaluate(ctx context.Context, req HookRequest) (HookResult, error)
}

// KeyHookFunc adapts a function into a KeyHook.
type KeyHookFunc func(context.Context, HookRequest) (HookResult, error)

// Evaluate implements KeyHook.
func (f KeyHookFunc) Evaluate(ctx context.Context, req HookRequest) (HookResult, error) {
	if f == nil {
		return HookResult{Decision: HookPass}, nil
	}
	return f(ctx, req)
}

// RateLimitConfig configures the net/http RateLimit middleware.
type RateLimitConfig struct {
	// Limiter is required and supplies clock/state.
	Limiter *Limiter
	// Rules is the per-route policy table. At least one valid rule is
	// required. Use PublicAuthRoutePolicies for the public auth preset.
	Rules []RouteRule
	// IPExtractor resolves the client IP. Nil uses a strict extractor that
	// ignores all forwarding headers and relies on RemoteAddr only.
	IPExtractor *IPExtractor
	// ClientIDExtractor resolves client_id for DimensionClientID. Nil uses
	// DefaultClientIDExtractor.
	ClientIDExtractor func(*http.Request) string
	// AccountIdentifierExtractor resolves the raw email/phone/account
	// identifier for DimensionAccountHash. Required when any rule uses
	// DimensionAccountHash; the value is hashed before keying and never
	// appears in metrics or responses.
	AccountIdentifierExtractor func(*http.Request) string
	// HashSecret optionally keys HashIdentifier with HMAC-SHA256.
	HashSecret []byte
	// KeyHook is optional per-key allow/deny override. Hook errors fail closed
	// with 503 and are counted in metrics.
	KeyHook KeyHook
	// Metrics is an optional in-memory counter set.
	Metrics *Metrics
}

type compiledRule struct {
	route      string
	method     string
	path       string
	prefix     bool
	policy     Policy
	dimensions []Dimension
	errorStyle ErrorStyle
}

// RateLimit is the compiled net/http rate-limit middleware.
type RateLimit struct {
	limiter *Limiter
	rules   []compiledRule
	keys    KeyConfig
	hook    KeyHook
	metrics *Metrics
}

// NewRateLimit validates cfg fail-closed and compiles the route policy table.
func NewRateLimit(cfg RateLimitConfig) (*RateLimit, error) {
	if cfg.Limiter == nil {
		return nil, errors.New("security: rate limit requires a Limiter")
	}
	if len(cfg.Rules) == 0 {
		return nil, errors.New("security: rate limit requires at least one RouteRule")
	}
	ipExtractor := cfg.IPExtractor
	if ipExtractor == nil {
		ipExtractor = strictIPExtractor()
	}
	compiled := make([]compiledRule, 0, len(cfg.Rules))
	type routeShape struct {
		signature string
	}
	shapes := make(map[string]routeShape)
	exactRoutes := make(map[string]string)
	requiresAccountExtractor := false
	var maxWindow time.Duration

	for _, raw := range cfg.Rules {
		rule, err := validateRule(raw)
		if err != nil {
			return nil, err
		}
		if rule.Policy.Window > maxWindow {
			maxWindow = rule.Policy.Window
		}
		for _, dim := range rule.Dimensions {
			if dim == DimensionAccountHash {
				requiresAccountExtractor = true
			}
		}
		dims := make([]string, 0, len(rule.Dimensions))
		for _, dim := range rule.Dimensions {
			dims = append(dims, string(dim))
		}
		signature := fmt.Sprintf("%s|%d|%d|%s|%s",
			rule.Policy.Algorithm, rule.Policy.Limit, rule.Policy.Burst,
			rule.Policy.Window, strings.Join(dims, ",")) + "|" + string(rule.ErrorStyle)
		if existing, ok := shapes[rule.Route]; ok {
			if existing.signature != signature {
				return nil, fmt.Errorf("security: route %q has inconsistent policy/dimensions/style across rules", rule.Route)
			}
		} else {
			shapes[rule.Route] = routeShape{signature: signature}
		}
		pattern := normalizeRulePath(rule.Path, rule.Match)
		exactKey := rule.Method + "\x00" + pattern + "\x00" + string(rule.Match)
		if prev, dup := exactRoutes[exactKey]; dup && prev != rule.Route {
			return nil, fmt.Errorf("security: duplicate route rule for %q between %q and %q", rule.Path, prev, rule.Route)
		}
		exactRoutes[exactKey] = rule.Route
		compiled = append(compiled, compiledRule{
			route:      rule.Route,
			method:     rule.Method,
			path:       pattern,
			prefix:     rule.Match == MatchPrefix,
			policy:     rule.Policy,
			dimensions: append([]Dimension(nil), rule.Dimensions...),
			errorStyle: rule.ErrorStyle,
		})
	}
	if requiresAccountExtractor && cfg.AccountIdentifierExtractor == nil {
		return nil, errors.New("security: DimensionAccountHash requires AccountIdentifierExtractor")
	}
	if cfg.Limiter.EntryTTL() < maxWindow {
		return nil, fmt.Errorf("security: limiter EntryTTL %s must be >= largest policy window %s",
			cfg.Limiter.EntryTTL(), maxWindow)
	}
	// Specific exact routes must win over prefix rules regardless of input
	// order; preserve declaration order within each group.
	sort.SliceStable(compiled, func(i, j int) bool {
		return !compiled[i].prefix && compiled[j].prefix
	})
	return &RateLimit{
		limiter: cfg.Limiter,
		rules:   compiled,
		keys: KeyConfig{
			IPExtractor:                ipExtractor,
			ClientIDExtractor:          cfg.ClientIDExtractor,
			AccountIdentifierExtractor: cfg.AccountIdentifierExtractor,
			HashSecret:                 cfg.HashSecret,
		},
		hook:    cfg.KeyHook,
		metrics: cfg.Metrics,
	}, nil
}

func normalizeRulePath(pattern string, match PathMatch) string {
	cleaned := path.Clean(pattern)
	if cleaned == "." {
		cleaned = "/"
	}
	if match == MatchPrefix && cleaned != "/" {
		cleaned += "/"
	}
	return cleaned
}

func normalizeRequestPath(raw string) string {
	if raw == "" {
		return "/"
	}
	cleaned := path.Clean(raw)
	if cleaned == "." {
		return "/"
	}
	return cleaned
}

func (rl *RateLimit) match(r *http.Request) (compiledRule, bool) {
	reqPath := normalizeRequestPath(r.URL.Path)
	for _, rule := range rl.rules {
		if rule.method != "" && rule.method != r.Method {
			continue
		}
		if rule.prefix {
			trimmed := strings.TrimSuffix(rule.path, "/")
			if reqPath == trimmed || strings.HasPrefix(reqPath, rule.path) {
				return rule, true
			}
			continue
		}
		if reqPath == rule.path {
			return rule, true
		}
	}
	return compiledRule{}, false
}

// RouteFor reports the matched route policy key for r. It is useful for
// diagnostics and tests; it does not consume limiter budget.
func (rl *RateLimit) RouteFor(r *http.Request) (string, bool) {
	if rl == nil || r == nil {
		return "", false
	}
	rule, ok := rl.match(r)
	if !ok {
		return "", false
	}
	return rule.route, true
}

// Middleware returns the standard net/http middleware function.
func (rl *RateLimit) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return rl.Wrap(next)
	}
}

// Wrap wraps next with rate limiting. Requests that match no rule pass
// through untouched and are not counted.
func (rl *RateLimit) Wrap(next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}
	if rl == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeRateLimitError(w, ErrorStyleNested, http.StatusServiceUnavailable, "rate_limit_unavailable", "rate limit check failed", 0)
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rule, matched := rl.match(r)
		if !matched {
			next.ServeHTTP(w, r)
			return
		}
		route := rule.route
		if rl.metrics != nil {
			rl.metrics.RecordRequest(route)
		}
		keyRes := rl.keys.build(r, route, rule.dimensions)
		if rl.hook != nil {
			result, err := rl.hook.Evaluate(r.Context(), HookRequest{
				Route:      route,
				Method:     r.Method,
				Path:       r.URL.Path,
				Key:        keyRes.key,
				Policy:     rule.policy,
				Dimensions: cloneDimensions(keyRes.dimensions),
			})
			if err != nil {
				if rl.metrics != nil {
					rl.metrics.RecordError(route)
				}
				writeRateLimitError(w, rule.errorStyle, http.StatusServiceUnavailable, "rate_limit_unavailable", "rate limit check failed", 0)
				return
			}
			switch result.Decision {
			case HookAllow:
				next.ServeHTTP(w, r)
				return
			case HookDeny:
				if rl.metrics != nil {
					rl.metrics.RecordLimited(route)
				}
				retry := result.RetryAfter
				if retry <= 0 {
					retry = time.Minute
				}
				writeRateLimitError(w, rule.errorStyle, http.StatusTooManyRequests, "rate_limit_exceeded", "Too many requests", retry)
				return
			case HookPass:
			default:
				if rl.metrics != nil {
					rl.metrics.RecordError(route)
				}
				writeRateLimitError(w, rule.errorStyle, http.StatusServiceUnavailable, "rate_limit_unavailable", "rate limit check failed", 0)
				return
			}
		}
		decision, err := rl.limiter.AllowContext(r.Context(), keyRes.key, rule.policy)
		if err != nil {
			if rl.metrics != nil {
				rl.metrics.RecordError(route)
			}
			writeRateLimitError(w, rule.errorStyle, http.StatusServiceUnavailable, "rate_limit_unavailable", "rate limit check failed", 0)
			return
		}
		if !decision.Allowed {
			if rl.metrics != nil {
				rl.metrics.RecordLimited(route)
			}
			writeRateLimitError(w, rule.errorStyle, http.StatusTooManyRequests, "rate_limit_exceeded", "Too many requests", decision.RetryAfter)
			return
		}
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(decision.Limit))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(decision.Remaining))
		next.ServeHTTP(w, r)
	})
}

func cloneDimensions(in map[Dimension]string) map[Dimension]string {
	out := make(map[Dimension]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func retryAfterSeconds(d time.Duration) int64 {
	if d <= 0 {
		return 1
	}
	secs := int64(math.Ceil(d.Seconds()))
	if secs < 1 {
		secs = 1
	}
	return secs
}

func writeRateLimitError(w http.ResponseWriter, style ErrorStyle, status int, code, message string, retryAfter time.Duration) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if status == http.StatusTooManyRequests {
		w.Header().Set("Retry-After", strconv.FormatInt(retryAfterSeconds(retryAfter), 10))
		w.Header().Set("X-RateLimit-Remaining", "0")
	}
	w.WriteHeader(status)
	switch style {
	case ErrorStyleOAuth:
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":             code,
			"error_description": message,
		})
	case ErrorStyleCode:
		_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{"code": code, "message": message},
		})
	}
}
