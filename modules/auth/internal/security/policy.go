package security

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

// Clock returns the current time. Injected into Limiter so tests and callers
// can control expiry and refill deterministically.
type Clock func() time.Time

func systemClock() time.Time { return time.Now() }

// Algorithm identifies the rate-limiting algorithm used by a Policy.
type Algorithm string

const (
	// AlgorithmTokenBucket allows a burst up to Burst and refills Limit tokens
	// per Window. It is the default when Algorithm is empty.
	AlgorithmTokenBucket Algorithm = "token_bucket"
	// AlgorithmSlidingWindow allows at most Limit requests in any rolling
	// Window.
	AlgorithmSlidingWindow Algorithm = "sliding_window"
)

// Policy describes one rate-limit policy. Limit and Window are required;
// Name is required (NewRateLimit may derive it from RouteRule.Route).
type Policy struct {
	Name      string
	Algorithm Algorithm
	// Limit is the sustained number of requests allowed per Window.
	Limit int
	// Window is the refill (token bucket) or rolling (sliding window) period.
	Window time.Duration
	// Burst is the token-bucket capacity. Zero defaults to Limit.
	// It must be zero for AlgorithmSlidingWindow.
	Burst int
}

func (p Policy) normalized() Policy {
	if p.Algorithm == "" {
		p.Algorithm = AlgorithmTokenBucket
	}
	if p.Algorithm == AlgorithmTokenBucket && p.Burst == 0 {
		p.Burst = p.Limit
	}
	return p
}

// Validate checks a policy fail-closed. Zero-value policy is invalid.
func (p Policy) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("security: policy name is required")
	}
	for _, r := range p.Name {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return fmt.Errorf("security: policy name %q contains whitespace or control characters", p.Name)
		}
	}
	alg := p.Algorithm
	if alg == "" {
		alg = AlgorithmTokenBucket
	}
	switch alg {
	case AlgorithmTokenBucket, AlgorithmSlidingWindow:
	default:
		return fmt.Errorf("security: policy %q has unknown algorithm %q", p.Name, p.Algorithm)
	}
	if p.Limit <= 0 {
		return fmt.Errorf("security: policy %q must have Limit > 0", p.Name)
	}
	if p.Window <= 0 {
		return fmt.Errorf("security: policy %q must have Window > 0", p.Name)
	}
	if p.Burst < 0 {
		return fmt.Errorf("security: policy %q must not have negative Burst", p.Name)
	}
	if alg == AlgorithmSlidingWindow && p.Burst != 0 {
		return fmt.Errorf("security: policy %q Burst is only supported for token_bucket", p.Name)
	}
	return nil
}

// Dimension identifies one request attribute included in a rate-limit key.
// The route key is always included as a namespace; DimensionRoute is accepted
// explicitly for readability and is idempotent.
type Dimension string

const (
	DimensionRoute       Dimension = "route"
	DimensionIP          Dimension = "ip"
	DimensionClientID    Dimension = "client_id"
	DimensionAccountHash Dimension = "account_hash"
)

func (d Dimension) valid() bool {
	switch d {
	case DimensionRoute, DimensionIP, DimensionClientID, DimensionAccountHash:
		return true
	default:
		return false
	}
}

// PathMatch selects exact or prefix path matching.
type PathMatch string

const (
	MatchExact  PathMatch = ""
	MatchPrefix PathMatch = "prefix"
)

// ErrorStyle selects the JSON error envelope used on 429/503 responses.
type ErrorStyle string

const (
	// ErrorStyleNested writes {"error":{"code":...,"message":...}} (authFlow/
	// partner/mobile/email-verification/password-reset convention).
	ErrorStyleNested ErrorStyle = ""
	// ErrorStyleOAuth writes {"error":...,"error_description":...} (OAuth
	// authorize/token/device convention).
	ErrorStyleOAuth ErrorStyle = "oauth"
	// ErrorStyleCode writes {"error":...} (hosted-login convention).
	ErrorStyleCode ErrorStyle = "code"
)

func (s ErrorStyle) valid() bool {
	switch s {
	case ErrorStyleNested, ErrorStyleOAuth, ErrorStyleCode:
		return true
	default:
		return false
	}
}

// RouteRule binds an HTTP method/path to a route key, Policy, key dimensions,
// and error envelope style.
type RouteRule struct {
	// Route is the stable policy/route key used for metrics and key
	// namespacing (e.g. "oauth.token"). It must not contain request-specific
	// values.
	Route string
	// Method is the exact HTTP method, or ""/"*" to match any method.
	Method string
	// Path is an exact path or, when Match is MatchPrefix, a path prefix that
	// must end with "/".
	Path  string
	Match PathMatch
	// Policy configures the limiter. If Policy.Name is empty it is derived
	// from Route; if set it must equal Route.
	Policy Policy
	// Dimensions configures key composition. Empty defaults to {DimensionIP}.
	Dimensions []Dimension
	// ErrorStyle selects the JSON error envelope. Empty uses ErrorStyleNested.
	ErrorStyle ErrorStyle
}

func validateRule(rule RouteRule) (RouteRule, error) {
	route := strings.TrimSpace(rule.Route)
	if route == "" {
		return rule, errors.New("security: route rule is missing Route")
	}
	if strings.ContainsAny(route, "|\r\n\t ") {
		return rule, fmt.Errorf("security: route %q contains invalid characters", route)
	}
	rule.Route = route
	method := strings.TrimSpace(strings.ToUpper(rule.Method))
	if method == "*" {
		method = ""
	}
	if method != "" {
		for _, r := range method {
			if r < 'A' || r > 'Z' {
				return rule, fmt.Errorf("security: route %q has invalid method %q", route, rule.Method)
			}
		}
	}
	rule.Method = method
	if rule.Path == "" || !strings.HasPrefix(rule.Path, "/") {
		return rule, fmt.Errorf("security: route %q path must start with /", route)
	}
	if strings.ContainsAny(rule.Path, "?#\r\n\t ") {
		return rule, fmt.Errorf("security: route %q path contains invalid characters", route)
	}
	switch rule.Match {
	case MatchExact:
	case MatchPrefix:
		if !strings.HasSuffix(rule.Path, "/") {
			return rule, fmt.Errorf("security: route %q prefix path must end with /", route)
		}
	default:
		return rule, fmt.Errorf("security: route %q has unknown match %q", route, rule.Match)
	}
	if rule.Policy.Name == "" {
		rule.Policy.Name = route
	} else if rule.Policy.Name != route {
		return rule, fmt.Errorf("security: route %q policy name %q must equal route", route, rule.Policy.Name)
	}
	if err := rule.Policy.Validate(); err != nil {
		return rule, err
	}
	rule.Policy = rule.Policy.normalized()
	if len(rule.Dimensions) == 0 {
		rule.Dimensions = []Dimension{DimensionIP}
	}
	seen := make(map[Dimension]struct{}, len(rule.Dimensions))
	for _, d := range rule.Dimensions {
		if !d.valid() {
			return rule, fmt.Errorf("security: route %q has unknown dimension %q", route, d)
		}
		if _, dup := seen[d]; dup {
			return rule, fmt.Errorf("security: route %q repeats dimension %q", route, d)
		}
		seen[d] = struct{}{}
	}
	if !rule.ErrorStyle.valid() {
		return rule, fmt.Errorf("security: route %q has unknown error style %q", route, rule.ErrorStyle)
	}
	return rule, nil
}

// PublicAuthRoutePolicies returns a fresh, conservative route policy preset
// for the public auth HTTP surface. It is a pure function and does not import
// the api package, so wiring can pass the result straight to NewRateLimit or
// adjust individual rules before construction.
//
// Defaults are intentionally conservative and process-local (complementing
// durable DB lockout and ceremony send limits):
//
//	OAuth
//	  authorize            GET/POST  120/min  burst 40  [ip]              oauth envelope
//	  token                POST       60/min  burst 20  [ip, client_id]   oauth envelope
//	  device/code          POST       20/min  burst 5   [ip, client_id]   oauth envelope
//	  device/activate      GET/POST   30/min  burst 10  [ip]              oauth envelope
//	  consent              GET/POST   60/min  burst 20  [ip]              oauth envelope
//	  mobile/request-code  POST       10/10m  burst 3   [ip]              nested envelope
//	  mobile/verify-code   POST       20/10m  burst 5   [ip]              nested envelope
//
//	Partner entry (all mounted under /v1/public)
//	  partner-entry/challenges (request)         POST  10/10m  burst 3   [ip]
//	  partner-entry/challenges/verify            POST  20/10m  burst 5   [ip]
//	  partner-entry/signup/challenges            POST  10/10m  burst 3   [ip]
//	  partner-entry/signup/challenges/verify     POST  20/10m  burst 5   [ip]
//	  partner-entry/signups (create)             POST   5/1h   burst 2   [ip]
//	  partner-entry/signups/{ref} (status)       GET   60/min  burst 20  [ip]
//	  partner-entry/handoffs (create)            POST  20/10m  burst 5   [ip]
//	  partner-entry/handoffs/consume             POST  20/10m  burst 5   [ip]
//	  partner-entry/bootstrap + partner-admin    GET  120/min  burst 40  [ip]
//	  partner-entry/offers                       GET  120/min  burst 40  [ip]
//
//	Password reset (legacy and /v1)
//	  password-resets/request-for-host   POST   5/15m  burst 2  [ip]
//	  password-resets/confirm-by-ref     POST  10/15m  burst 3  [ip]
//
//	Email verification (legacy and /v1)
//	  email-verifications/verify-by-ref  POST  20/15m  burst 5  [ip]
//	  email-verifications/resend-for-host POST  5/15m  burst 2  [ip]
//
//	Hosted login (/v1/public)
//	  hosted-login/context  POST  60/5m  burst 15  [ip]  code envelope
//	  hosted-login/session  POST  20/5m  burst 5   [ip]  code envelope
//
// Body-derived email/phone identifiers are not read by the middleware by
// default. Wiring that wants an account/email dimension can add
// DimensionAccountHash to a rule and supply AccountIdentifierExtractor.
// Because the single 1h window is the largest preset window, a Limiter wired
// for this preset must use EntryTTL >= 1h (NewRateLimit enforces this).
func PublicAuthRoutePolicies() []RouteRule {
	type pathSpec struct {
		path  string
		match PathMatch
	}
	both := func(path string) []pathSpec {
		return []pathSpec{{path: path}, {path: "/v1" + path}}
	}
	only := func(path string) []pathSpec {
		return []pathSpec{{path: path}}
	}
	var rules []RouteRule
	add := func(route, method string, paths []pathSpec, alg Algorithm, limit int, window time.Duration, burst int, dims []Dimension, style ErrorStyle) {
		for _, p := range paths {
			rules = append(rules, RouteRule{
				Route:      route,
				Method:     method,
				Path:       p.path,
				Match:      p.match,
				Policy:     Policy{Name: route, Algorithm: alg, Limit: limit, Window: window, Burst: burst},
				Dimensions: append([]Dimension(nil), dims...),
				ErrorStyle: style,
			})
		}
	}
	ip := []Dimension{DimensionIP}
	ipClient := []Dimension{DimensionIP, DimensionClientID}
	tb := AlgorithmTokenBucket

	// OAuth surface (plain net/http handlers: writeOAuthJSON error envelope).
	add("oauth.authorize", "GET", both("/oauth/authorize"), tb, 120, time.Minute, 40, ip, ErrorStyleOAuth)
	add("oauth.authorize", "POST", both("/oauth/authorize"), tb, 120, time.Minute, 40, ip, ErrorStyleOAuth)
	add("oauth.token", "POST", both("/oauth/token"), tb, 60, time.Minute, 20, ipClient, ErrorStyleOAuth)
	add("oauth.device.code", "POST", both("/oauth/device/code"), tb, 20, time.Minute, 5, ipClient, ErrorStyleOAuth)
	add("oauth.device.activate", "GET", both("/oauth/device/activate"), tb, 30, time.Minute, 10, ip, ErrorStyleOAuth)
	add("oauth.device.activate", "POST", both("/oauth/device/activate"), tb, 30, time.Minute, 10, ip, ErrorStyleOAuth)
	add("oauth.consent", "GET", both("/oauth/consent"), tb, 60, time.Minute, 20, ip, ErrorStyleOAuth)
	add("oauth.consent", "POST", both("/oauth/consent"), tb, 60, time.Minute, 20, ip, ErrorStyleOAuth)
	add("oauth.mobile.request_code", "POST", both("/oauth/mobile/request-code"), tb, 10, 10*time.Minute, 3, ip, ErrorStyleNested)
	add("oauth.mobile.verify_code", "POST", both("/oauth/mobile/verify-code"), tb, 20, 10*time.Minute, 5, ip, ErrorStyleNested)

	// Partner entry / public signup surface (/v1/public, nested envelope).
	add("partner.entry.bootstrap", "GET", only("/v1/public/partner-entry/bootstrap"), tb, 120, time.Minute, 40, ip, ErrorStyleNested)
	add("partner.entry.admin_bootstrap", "GET", only("/v1/public/partner-admin/bootstrap"), tb, 120, time.Minute, 40, ip, ErrorStyleNested)
	add("partner.entry.offers", "GET", only("/v1/public/partner-entry/offers"), tb, 120, time.Minute, 40, ip, ErrorStyleNested)
	add("partner.entry.challenges.request", "POST", only("/v1/public/partner-entry/challenges"), tb, 10, 10*time.Minute, 3, ip, ErrorStyleNested)
	add("partner.entry.challenges.verify", "POST", only("/v1/public/partner-entry/challenges/verify"), tb, 20, 10*time.Minute, 5, ip, ErrorStyleNested)
	add("partner.entry.signup.challenges.request", "POST", only("/v1/public/partner-entry/signup/challenges"), tb, 10, 10*time.Minute, 3, ip, ErrorStyleNested)
	add("partner.entry.signup.challenges.verify", "POST", only("/v1/public/partner-entry/signup/challenges/verify"), tb, 20, 10*time.Minute, 5, ip, ErrorStyleNested)
	add("partner.entry.signups.create", "POST", only("/v1/public/partner-entry/signups"), tb, 5, time.Hour, 2, ip, ErrorStyleNested)
	add("partner.entry.signups.status", "GET", []pathSpec{{path: "/v1/public/partner-entry/signups/", match: MatchPrefix}}, tb, 60, time.Minute, 20, ip, ErrorStyleNested)
	add("partner.entry.handoffs.create", "POST", only("/v1/public/partner-entry/handoffs"), tb, 20, 10*time.Minute, 5, ip, ErrorStyleNested)
	add("partner.entry.handoffs.consume", "POST", only("/v1/public/partner-entry/handoffs/consume"), tb, 20, 10*time.Minute, 5, ip, ErrorStyleNested)

	// Password reset surface (legacy and /v1, nested envelope).
	add("password_reset.request", "POST", both("/password-resets/request-for-host"), tb, 5, 15*time.Minute, 2, ip, ErrorStyleNested)
	add("password_reset.confirm", "POST", both("/password-resets/confirm-by-ref"), tb, 10, 15*time.Minute, 3, ip, ErrorStyleNested)

	// Email verification surface (legacy and /v1, nested envelope).
	add("email_verification.verify", "POST", both("/email-verifications/verify-by-ref"), tb, 20, 15*time.Minute, 5, ip, ErrorStyleNested)
	add("email_verification.resend", "POST", both("/email-verifications/resend-for-host"), tb, 5, 15*time.Minute, 2, ip, ErrorStyleNested)

	// Hosted login surface (/v1/public, flat {"error":code} envelope).
	add("hosted_login.context", "POST", only("/v1/public/hosted-login/context"), tb, 60, 5*time.Minute, 15, ip, ErrorStyleCode)
	add("hosted_login.session", "POST", only("/v1/public/hosted-login/session"), tb, 20, 5*time.Minute, 5, ip, ErrorStyleCode)

	return rules
}
