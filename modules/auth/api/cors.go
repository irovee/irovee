package api

// Wave-5 CORS policy middleware and preflight response helper (plain
// net/http, pilot style). Mounted explicitly via MountCORS; no generated
// route edits. Exact origin matching only (no wildcard widening); per-client
// evaluation (when ClientIDHeader is configured) fails closed on missing,
// ambiguous, disabled, or misconfigured clients.

import (
	"net/http"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	CORSAllowedMethods      = "GET,POST,PUT,PATCH,DELETE,OPTIONS"
	CORSAllowedHeaders      = "Authorization,Content-Type,X-CSRF-Token,X-Tenant-Id,X-Tenant-ID,X-API-KEY,X-WebAuthn-Binding,X-WebAuthn-Challenge-ID,X-Passkey-Nickname,X-OAuth-Client-ID,Idempotency-Key"
	CORSMaxAgeSeconds       = "600"
	CORSDefaultClientHeader = "X-OAuth-Client-ID"
)

type CORSHTTPOptions struct {
	StaticOrigins    []string
	AllowCredentials bool
	CacheTTL         time.Duration
	Policy           *ceremony.CORSOriginPolicy
	// ClientIDHeader enables per-client evaluation. When non-empty, the
	// request must carry that header naming an active unambiguous client
	// whose settings/origins allow the Origin; missing/unknown client is
	// denied (fail closed). Empty uses the global static+dynamic policy.
	ClientIDHeader string
}

type corsHTTP struct {
	policy *ceremony.CORSOriginPolicy
	opts   CORSHTTPOptions
}

func newCORSHTTP(h *Handler, opts CORSHTTPOptions) *corsHTTP {
	policy := opts.Policy
	if policy == nil {
		var st *store.Store
		if h != nil {
			st = h.store
		}
		policy = ceremony.NewCORSOriginPolicy(st, opts.StaticOrigins, opts.CacheTTL)
	}
	return &corsHTTP{policy: policy, opts: opts}
}

// MountCORS registers a catch-all OPTIONS preflight handler on mux. Normal
// responses obtain headers through CORSMiddleware.
func (h *Handler) MountCORS(mux *http.ServeMux, opts CORSHTTPOptions) {
	if mux == nil {
		return
	}
	ch := newCORSHTTP(h, opts)
	mux.HandleFunc("OPTIONS /", ch.servePreflight)
}

// CORSMiddleware wraps next with exact CORS header emission, preflight
// handling, and the generated-list route permission guard. Both OSS Routes()
// and the EE tenant overlay compose this outermost middleware, so generated
// Auth CRUD list routes are permission-checked in both runtimes. Denied
// origins receive no Access-Control-Allow-Origin header; OPTIONS still
// returns 204 (legacy behavior) without allow headers.
func (h *Handler) CORSMiddleware(opts CORSHTTPOptions) func(http.Handler) http.Handler {
	ch := newCORSHTTP(h, opts)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin, allowed := ch.allowedOrigin(r)
			if allowed {
				applyCORSHeaders(w, origin, ch.opts.AllowCredentials)
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if next != nil {
				requireGeneratedListPermission(next).ServeHTTP(w, r)
			}
		})
	}
}

func (ch *corsHTTP) servePreflight(w http.ResponseWriter, r *http.Request) {
	origin, allowed := ch.allowedOrigin(r)
	WriteCORSPreflight(w, origin, allowed, ch.opts.AllowCredentials)
}

func (ch *corsHTTP) allowedOrigin(r *http.Request) (string, bool) {
	if r == nil || ch == nil || ch.policy == nil {
		return "", false
	}
	rawOrigin := strings.TrimSpace(r.Header.Get("Origin"))
	if rawOrigin == "" {
		return "", false
	}
	normalized, ok := ceremony.NormalizeBrowserOrigin(rawOrigin)
	if !ok {
		return "", false
	}
	if header := strings.TrimSpace(ch.opts.ClientIDHeader); header != "" {
		clientID := strings.TrimSpace(r.Header.Get(header))
		if clientID == "" {
			return normalized, false
		}
		allowed, err := ch.policy.EvaluateClient(r.Context(), clientID, normalized)
		if err != nil {
			return normalized, false
		}
		return normalized, allowed
	}
	return normalized, ch.policy.IsAllowed(r.Context(), normalized)
}

func applyCORSHeaders(w http.ResponseWriter, origin string, allowCredentials bool) {
	if origin == "" {
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Vary", "Origin")
	if allowCredentials {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	w.Header().Set("Access-Control-Allow-Methods", CORSAllowedMethods)
	w.Header().Set("Access-Control-Allow-Headers", CORSAllowedHeaders)
	w.Header().Set("Access-Control-Max-Age", CORSMaxAgeSeconds)
}

// WriteCORSPreflight writes the exact preflight response: 204 No Content,
// with allow headers only when allowed. Never emits a wildcard.
func WriteCORSPreflight(w http.ResponseWriter, origin string, allowed, allowCredentials bool) {
	if allowed && origin != "" {
		applyCORSHeaders(w, origin, allowCredentials)
	}
	w.WriteHeader(http.StatusNoContent)
}
