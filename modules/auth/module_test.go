package auth_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/app/harness"
	"github.com/irovee/irovee/app/harness/harnesstest"
	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/api"
)

// withGeneratedListClaims supplies verified generated-list read claims for
// the direct OSS harness probes that exercise allowed list access.
func withGeneratedListClaims(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if permission, ok := api.GeneratedListPermissionForPath(r.URL.Path); ok {
			claims := &httpx.Claims{
				TenantID:    "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a",
				AppID:       "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b",
				ScopeType:   "tenant",
				Permissions: []string{permission},
			}
			claims.Subject = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
			r = r.WithContext(httpx.WithClaims(r.Context(), claims))
		}
		next.ServeHTTP(w, r)
	})
}

func authModuleHarness(t *testing.T, mod *authmod.Module) harness.Module {
	t.Helper()
	hm := mod.HarnessModule()
	hm.Routes = withGeneratedListClaims(hm.Routes)
	return hm
}

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAuthEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "auth")
	mod, err := authmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_auth_core.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO auth.accounts
		(id, principal_type, realm_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), 'human', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'active', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	if err := fx.Harness.Register(authModuleHarness(t, mod)); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/auth/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/auth/v1/accounts"), "human", "accounts")
	fx.MustGet(t, "/auth/v1/sessions?limit=5")
}

// Bulk tables end to end (add-only coverage for the 106-table full
// move): boot the module with core + bulk DDL, seed the partner tier
// and registry tables, serve, assert. The pre-existing ceremony test
// above is untouched.
func TestAuthBulkTablesEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "auth")
	ddl := harnesstest.ReadDDL(t, "db/migrations/0001_auth_core.up.sql") +
		"\n" + harnesstest.ReadDDL(t, "db/migrations/0002_auth_bulk.up.sql")
	mod, err := authmod.New(ctx, fx.Pool, ddl)
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	for _, seed := range []string{
		`INSERT INTO auth.tenants (id, name, slug, app_id)
			VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'Acme', 'acme', '0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b')`,
		`INSERT INTO auth.partners (id, name, slug)
			VALUES ('0198f1a4-7c0e-7d00-8000-000000000001', 'Platform', 'platform')`,
		`INSERT INTO auth.partner_customer_continuity_operations
			(id, tenant_id, partner_id, command_id, action, evidence_ref, reason, resulting_status, resulting_partner_id, sales_blocked, created_by)
			VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7d00-8000-000000000001',
				'0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', 'suspend', 'ev-1', 'routine', 'suspended',
				'0198f1a4-7c0e-7d00-8000-000000000001', false, 'seed')`,
		`INSERT INTO auth.partner_public_signups
			(id, partner_id, entry_host, signup_session_id, idempotency_key, offer_version_ref, customer_name, customer_code, administrator_name, status)
			VALUES (gen_random_uuid(), '0198f1a4-7c0e-7d00-8000-000000000001', 'signup.example.com',
				'0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d', 'idem-bulk-1', '0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e',
				'Acme', 'ACME-1', 'Ada', 'submitted')`,
		`INSERT INTO auth.partner_entry_challenges
			(id, partner_id, entry_host, email_hash, email_ciphertext, code_hash, expires_at)
			VALUES (gen_random_uuid(), '0198f1a4-7c0e-7d00-8000-000000000001', 'login.example.com', 'bulk-ehash-1', '\x62756c6b2d6331', 'bulk-chash-1', now() + interval '1 hour')`,
	} {
		if _, err := fx.Pool.Exec(ctx, seed); err != nil {
			t.Fatalf("seed bulk: %v", err)
		}
	}
	if err := fx.Harness.Register(authModuleHarness(t, mod)); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/auth/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/auth/v1/tenants"), "acme", "tenants")
	harnesstest.Contains(t, fx.MustGet(t, "/auth/v1/partners"), "platform", "partners")
	harnesstest.Contains(t, fx.MustGet(t, "/auth/v1/partner-customer-continuity-operations"), "suspend", "continuity")
	harnesstest.Contains(t, fx.MustGet(t, "/auth/v1/partner-public-signups"), "ACME-1", "signups")
	harnesstest.Contains(t, fx.MustGet(t, "/auth/v1/partner-entry-challenges"), "bulk-ehash-1", "challenges")
}
