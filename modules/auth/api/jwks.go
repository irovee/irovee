package api

// Wave-2 JWKS route: read-only serving of the stored signing keys.
//
// GET /v1/jwks?realm_id=<uuid> returns {"keys": [...]} with public
// JWKs for the realm's active + retiring keys. Public, no auth, no
// tenant context (keys are public verification material; realm_id
// is routing, not authority). Cacheable for 5 minutes.
//
// Wiring: generated api.gen.go owns Routes() and must not be
// edited, so this file exposes MountWave2 for harnesses that want
// the route alongside the generated lists.

import (
	"net/http"
	"strings"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

// jwksCacheControl bounds client/CDN caching of public key material.
const jwksCacheControl = "public, max-age=300"

// MountWave2 registers the hand-written wave-2 routes on mux.
func (h *Handler) MountWave2(mux *http.ServeMux) {
	mux.HandleFunc("/v1/jwks", h.serveJWKS)
}

func (h *Handler) serveJWKS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	realmID := strings.TrimSpace(r.URL.Query().Get("realm_id"))
	if realmID == "" {
		http.Error(w, `{"error":"realm_id is required"}`, http.StatusBadRequest)
		return
	}
	doc, err := ceremony.JWKSForRealm(r.Context(), h.store, h.store.Pool(), realmID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.Header().Set("cache-control", jwksCacheControl)
	writeJSON(w, doc)
}
