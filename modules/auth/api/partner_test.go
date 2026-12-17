package api_test

// Wave-5 partner HTTP route proofs: plain net/http handlers mounted via
// MountPartnerEntry / MountPartnerAdmin / MountPartnerOnboarding /
// MountPartnerContinuity. Covers happy paths, strict JSON authority-field
// rejection, exact-host resolution, cookie-bound signup, claims-derived
// admin scope, and fail-closed missing scope.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	paPartner      = "0198f1a4-7c0e-7d00-8000-000000000201"
	paOtherPartner = "0198f1a4-7c0e-7d00-8000-000000000202"
	paApp          = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	paRealm        = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	paCustomer     = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	paSeller       = "0198f1a4-7c0e-7a2a-8a2a-8a2a8a2a8a2a"
	paAccount      = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	paClient       = "0198f1a4-7c0e-7f10-8000-000000000211"
	paAdminClient  = "0198f1a4-7c0e-7f10-8000-000000000212"
	paSecret       = "partner-api-test-secret"
	paEntryHost    = "app.partner.test"
	paAdminHost    = "admin.partner.test"
	paCustomerHost = "acme.partner.test"
)

func partnerAPIPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
		t.Fatal(err)
	}
	for _, mig := range []string{
		"../db/migrations/0001_auth_core.up.sql",
		"../db/migrations/0002_auth_bulk.up.sql",
		"../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	return ctx, pool, store.New(pool)
}

func partnerAPIUUID(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	ms := uint64(time.Now().UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func seedPartnerAPIBase(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed partner api: %v\n%s", err, sql)
		}
	}
	exec(`INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'local', 'https://auth.partner.test', 'Partner Realm', 'partner.test', 'Partner Realm', 'partner-realm', 'active', $2::uuid, $2::uuid)`,
		paRealm, paAccount)
	exec(`INSERT INTO auth.partners (id, name, slug, status, brand_config_json)
		VALUES ($1::uuid, 'Partner One', 'partner-one', 'active', '{"display_name":"Partner One"}'::jsonb),
		       ($2::uuid, 'Other Partner', 'other-partner', 'active', '{}'::jsonb)`, paPartner, paOtherPartner)
	exec(`INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, partner_id, created_by, updated_by)
		VALUES ($1::uuid, 'Partner App', 'partner-app', $2::uuid, 'active', 'multitenant', 'disabled', $3::uuid, $4::uuid, $4::uuid)`,
		paApp, paRealm, paPartner, paAccount)
	exec(`INSERT INTO auth.clients (id, application_id, name, secret_hash, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'partner-app:customer-web', 'x', 'seed', 'seed'),
		       ($3::uuid, $2::uuid, 'partner-app:admin-web', 'x', 'seed', 'seed')`, paClient, paApp, paAdminClient)
	exec(`WITH ai AS (
		INSERT INTO auth.app_identities
			(id, application_id, site_id, handle, display_name, audience,
			 resource_server_id, api_client_id, customer_web_client_id,
			 admin_web_client_id, mobile_client_id, identity_policy,
			 configuration_digest, status)
		VALUES (gen_random_uuid(), $1::uuid, 'partner-site', 'partner-handle', 'Partner Identity', 'urn:partner',
		 gen_random_uuid(), $2::uuid, $2::uuid, $3::uuid, $2::uuid,
		 '{}'::jsonb, 'digest', 'ready')
		RETURNING id, application_id
	)
	INSERT INTO auth.app_identity_domains
		(id, application_id, app_identity_id, environment_key, surface_key, hostname, origin, status)
	SELECT gen_random_uuid(), application_id, id, 'prod', 'customer_web', $4::text, 'https://' || $4::text, 'active' FROM ai
	UNION ALL
	SELECT gen_random_uuid(), application_id, id, 'prod', 'admin_web', $5::text, 'https://' || $5::text, 'active' FROM ai`,
		paApp, paClient, paAdminClient, paEntryHost, paAdminHost)
	exec(`INSERT INTO auth.tenants (id, name, slug, app_id, partner_id, active)
		VALUES ($1::uuid, 'Acme Customer', 'acme-customer', $3::uuid, $4::uuid, true),
		       ($2::uuid, 'Partner Seller', 'partner-seller', $3::uuid, $4::uuid, true)`,
		paCustomer, paSeller, paApp, paPartner)
	exec(`UPDATE auth.partners SET signup_billing_tenant_id = $2::uuid WHERE id = $1::uuid`, paPartner, paSeller)
	exec(`INSERT INTO auth.tenant_domains (id, tenant_id, domain_type, host, is_primary, site_key, status, tenant_ref_id)
		VALUES (gen_random_uuid(), $1::uuid, 'custom', $2, true, 'partner-site', 'active', $1::uuid)`,
		paCustomer, paCustomerHost)
	exec(`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`, paAccount, paRealm)
	exec(`INSERT INTO auth.account_identifiers
		(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'email', $3, 'sealed', 'verified', $1::uuid, $1::uuid)`,
		paAccount, paRealm, ceremony.HashAccountIdentifier(paSecret, "owner@example.com"))
	exec(`INSERT INTO auth.tenant_memberships (id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`, paCustomer, paAccount)
	exec(`INSERT INTO auth.partner_memberships
		(id, partner_id, principal_type, principal_id, email, role, status, activated_at, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, 'user', $2::uuid, 'owner@example.com', 'partner_super_admin', 'active', now(), 'seed', 'seed')`,
		paPartner, paAccount)
}

type partnerAPINotifier struct {
	code string
}

func (n *partnerAPINotifier) SendPartnerEntryCode(_ context.Context, event ceremony.PartnerEntryCodeNotification) error {
	n.code = event.Code
	return nil
}

func partnerAPIWithClaims(req *http.Request, tenantID, subject string, platformAdmin, partnerAdmin bool, partnerID string) *http.Request {
	claims := &httpx.Claims{
		TenantID: tenantID, AppID: paApp, RealmID: paRealm,
		ScopeType: "tenant", PlatformAdmin: platformAdmin, PartnerAdmin: partnerAdmin, PartnerID: partnerID,
		Permissions: wave5AllRoutePermissions(),
	}
	claims.Subject = subject
	if tenantID == "" {
		claims.ScopeType = "app"
	}
	if platformAdmin {
		claims.ID = "partner-api-test-jti"
	}
	return req.WithContext(httpx.WithClaims(req.Context(), claims))
}

func partnerAPIDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode json (%s): %v", rec.Body.String(), err)
	}
	return body
}

func TestPartnerEntryHTTPJourneyAndAuthorityRejections(t *testing.T) {
	ctx, pool, st := partnerAPIPool(t)
	seedPartnerAPIBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	notifier := &partnerAPINotifier{}
	gateway := ceremony.NewInProcessPartnerSignupGateway(ceremony.PartnerSignupOffer{
		OfferVersionRef: "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e", ProductKey: "school", Name: "School",
	})
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountPartnerEntry(mux, api.PartnerEntryHTTPOptions{
		Ceremony: ceremony.Config{TokenSecret: paSecret}, Issuer: "https://auth.partner.test",
		Notifier: notifier, Gateway: gateway, Now: func() time.Time { return now },
	})

	do := func(req *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// Bootstrap routes resolve only the exact registered host.
	rec := do(httptest.NewRequest(http.MethodGet, "/v1/public/partner-entry/bootstrap", nil))
	rec = do(partnerRequestWithHost(httptest.NewRequest(http.MethodGet, "/v1/public/partner-entry/bootstrap", nil), paEntryHost))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"partner_slug":"partner-one"`) ||
		rec.Header().Get("cache-control") != "no-store" {
		t.Fatalf("bootstrap status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = do(partnerRequestWithHost(httptest.NewRequest(http.MethodGet, "/v1/public/partner-admin/bootstrap", nil), paAdminHost))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"application_id":"`+paApp+`"`) {
		t.Fatalf("admin bootstrap status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = do(partnerRequestWithHost(httptest.NewRequest(http.MethodGet, "/v1/public/partner-entry/bootstrap", nil), "app.unknown.test"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown host bootstrap status=%d", rec.Code)
	}

	// Payload tenant/partner selectors are rejected on code request.
	badReq := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/challenges",
		strings.NewReader(`{"email":"owner@example.com","tenant_id":"`+paCustomer+`"}`)), paEntryHost)
	if rec := do(badReq); rec.Code != http.StatusBadRequest {
		t.Fatalf("tenant payload must be rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}
	req := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/challenges",
		strings.NewReader(`{"email":"owner@example.com"}`)), paEntryHost)
	rec = do(req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("challenge request status=%d body=%s", rec.Code, rec.Body.String())
	}
	loginBody := partnerAPIDecode(t, rec)
	loginChallenge := loginBody["challenge_id"].(string)
	loginCode := notifier.code
	if loginChallenge == "" || len(loginCode) != 6 || int(loginBody["expires_in_seconds"].(float64)) != 600 {
		t.Fatalf("challenge response mismatch: %s", rec.Body.String())
	}

	// Verify rejects payload authority fields, then verifies the code.
	badVerify := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/challenges/verify",
		strings.NewReader(`{"challenge_id":"`+loginChallenge+`","code":"`+loginCode+`","partner_id":"`+paPartner+`"}`)), paEntryHost)
	if rec := do(badVerify); rec.Code != http.StatusBadRequest {
		t.Fatalf("partner payload must be rejected: status=%d", rec.Code)
	}
	verifyReq := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/challenges/verify",
		strings.NewReader(`{"challenge_id":"`+loginChallenge+`","code":"`+loginCode+`"}`)), paEntryHost)
	rec = do(verifyReq)
	if rec.Code != http.StatusOK || int(partnerAPIDecode(t, rec)["count"].(float64)) != 1 {
		t.Fatalf("verify status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Handoff create/consume binds the exact customer host.
	handoffReq := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/handoffs",
		strings.NewReader(`{"challenge_id":"`+loginChallenge+`","customer_host":"`+paCustomerHost+`"}`)), paEntryHost)
	rec = do(handoffReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("handoff create status=%d body=%s", rec.Code, rec.Body.String())
	}
	handoffRaw := partnerAPIDecode(t, rec)["handoff"].(string)
	consumeBad := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/handoffs/consume",
		strings.NewReader(`{"handoff":"`+handoffRaw+`"}`)), "acme.other.test")
	if rec := do(consumeBad); rec.Code != http.StatusBadRequest {
		t.Fatalf("handoff wrong host status=%d body=%s", rec.Code, rec.Body.String())
	}
	consumeReq := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/handoffs/consume",
		strings.NewReader(`{"handoff":"`+handoffRaw+`"}`)), paCustomerHost)
	rec = do(consumeReq)
	if rec.Code != http.StatusOK || partnerAPIDecode(t, rec)["email"] != "owner@example.com" {
		t.Fatalf("handoff consume status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Public signup: offers, signup challenge/verify cookie, create, status.
	offersReq := partnerRequestWithHost(httptest.NewRequest(http.MethodGet, "/v1/public/partner-entry/offers", nil), paEntryHost)
	rec = do(offersReq)
	if rec.Code != http.StatusOK || len(partnerAPIDecode(t, rec)["offers"].([]any)) != 1 {
		t.Fatalf("offers status=%d body=%s", rec.Code, rec.Body.String())
	}
	signupChallengeReq := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/signup/challenges",
		strings.NewReader(`{"email":"owner@example.com"}`)), paEntryHost)
	rec = do(signupChallengeReq)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("signup challenge status=%d body=%s", rec.Code, rec.Body.String())
	}
	signupChallenge := partnerAPIDecode(t, rec)["challenge_id"].(string)
	signupCode := notifier.code
	signupVerifyReq := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/signup/challenges/verify",
		strings.NewReader(`{"challenge_id":"`+signupChallenge+`","code":"`+signupCode+`"}`)), paEntryHost)
	rec = do(signupVerifyReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("signup verify status=%d body=%s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	var signupCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "__Host-pm-partner-signup" {
			signupCookie = c
		}
	}
	if signupCookie == nil || !signupCookie.HttpOnly || !signupCookie.Secure || signupCookie.MaxAge != 900 || signupCookie.Value == "" {
		t.Fatalf("signup cookie not hardened: %+v", cookies)
	}

	createBody := `{"offer_version_ref":"0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e","customer_name":"Acme Rig","customer_code":"acme-rig","administrator_name":"Owner","branding":{"display_name":"Acme"}}`
	missingCookie := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/signups", strings.NewReader(createBody)), paEntryHost)
	missingCookie.Header.Set("Idempotency-Key", "idem-1")
	if rec := do(missingCookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing signup cookie status=%d body=%s", rec.Code, rec.Body.String())
	}
	createReq := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/signups", strings.NewReader(createBody)), paEntryHost)
	createReq.Header.Set("Idempotency-Key", "idem-1")
	createReq.AddCookie(&http.Cookie{Name: "__Host-pm-partner-signup", Value: signupCookie.Value})
	rec = do(createReq)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("signup create status=%d body=%s", rec.Code, rec.Body.String())
	}
	created := partnerAPIDecode(t, rec)
	signupRef := created["signup_ref"].(string)
	if signupRef == "" || created["status"] != "provisioning" {
		t.Fatalf("signup create mismatch: %s", rec.Body.String())
	}
	// Payload authority fields rejected even with a valid cookie.
	badCreateReq := partnerRequestWithHost(httptest.NewRequest(http.MethodPost, "/v1/public/partner-entry/signups",
		strings.NewReader(`{"offer_version_ref":"0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e","customer_name":"Acme","customer_code":"acme-2","administrator_name":"Owner","partner_id":"`+paPartner+`"}`)), paEntryHost)
	badCreateReq.Header.Set("Idempotency-Key", "idem-bad")
	badCreateReq.AddCookie(&http.Cookie{Name: "__Host-pm-partner-signup", Value: signupCookie.Value})
	if rec := do(badCreateReq); rec.Code != http.StatusBadRequest {
		t.Fatalf("signup payload partner_id must be rejected: status=%d", rec.Code)
	}
	statusReq := partnerRequestWithHost(httptest.NewRequest(http.MethodGet, "/v1/public/partner-entry/signups/"+signupRef, nil), paEntryHost)
	rec = do(statusReq)
	if rec.Code != http.StatusOK || partnerAPIDecode(t, rec)["status"] != "provisioning" {
		t.Fatalf("signup status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Query authority selector rejected.
	badQuery := partnerRequestWithHost(httptest.NewRequest(http.MethodGet, "/v1/public/partner-entry/signups/"+signupRef+"?partner_id="+paOtherPartner, nil), paEntryHost)
	if rec := do(badQuery); rec.Code != http.StatusBadRequest {
		t.Fatalf("query partner_id must be rejected: status=%d", rec.Code)
	}
}

func partnerRequestWithHost(req *http.Request, host string) *http.Request {
	req.Header.Set("X-PebbleMonk-Request-Host", host)
	return req
}

func TestPartnerAdminHTTPRoutesScopeAndAuthority(t *testing.T) {
	ctx, pool, st := partnerAPIPool(t)
	seedPartnerAPIBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountPartnerAdmin(mux, api.PartnerAdminHTTPOptions{
		Ceremony: ceremony.Config{TokenSecret: paSecret}, InviteBaseURL: "https://auth.partner.test",
		Now: func() time.Time { return now },
	})
	do := func(req *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	partnerAdminReq := func(method, path, body string) *http.Request {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		return partnerAPIWithClaims(req, paSeller, paAccount, false, true, paPartner)
	}
	platformReq := func(method, path, body string) *http.Request {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		return partnerAPIWithClaims(req, "", paAccount, true, false, "")
	}

	// Missing claims fails closed.
	if rec := do(httptest.NewRequest(http.MethodPost, "/v1/partner-admin-invites", strings.NewReader(`{"email":"owner@example.com"}`))); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing claims status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Payload partner_id/tenant_id authority selectors are rejected.
	if rec := do(partnerAdminReq(http.MethodPost, "/v1/partner-admin-invites",
		`{"partner_id":"`+paOtherPartner+`","email":"owner@example.com"}`)); rec.Code != http.StatusBadRequest {
		t.Fatalf("payload partner_id must be rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := do(partnerAdminReq(http.MethodPost, "/v1/partner-admin-invites",
		`{"tenant_id":"`+paCustomer+`","email":"owner@example.com"}`)); rec.Code != http.StatusBadRequest {
		t.Fatalf("payload tenant_id must be rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Partner admin creates for own partner from claims.
	rec := do(partnerAdminReq(http.MethodPost, "/v1/partner-admin-invites", `{"email":"owner@example.com","role":"partner_admin"}`))
	if rec.Code != http.StatusCreated {
		t.Fatalf("partner admin create invite status=%d body=%s", rec.Code, rec.Body.String())
	}
	inviteBody := partnerAPIDecode(t, rec)
	inviteID, _ := inviteBody["id"].(string)
	inviteToken, _ := inviteBody["token"].(string)
	if inviteID == "" || inviteToken == "" || inviteBody["partner_id"] != paPartner {
		t.Fatalf("invite response mismatch: %s", rec.Body.String())
	}
	// Platform admin targets via resource path; partner admin cannot cross partners.
	rec = do(platformReq(http.MethodPost, "/v1/partners/"+paOtherPartner+"/admin-invites", `{"email":"other@example.com"}`))
	if rec.Code != http.StatusCreated {
		t.Fatalf("platform path invite status=%d body=%s", rec.Code, rec.Body.String())
	}
	otherInviteID := partnerAPIDecode(t, rec)["id"].(string)
	if rec := do(partnerAdminReq(http.MethodPost, "/v1/partners/"+paOtherPartner+"/admin-invites", `{"email":"x@example.com"}`)); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-partner create status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Accept invite uses authenticated subject (no partner/tenant payload).
	acceptReq := httptest.NewRequest(http.MethodPost, "/v1/partner-admin-invites/accept", strings.NewReader(`{"token":"`+inviteToken+`"}`))
	acceptReq = partnerAPIWithClaims(acceptReq, paSeller, paAccount, false, false, "")
	rec = do(acceptReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("accept invite status=%d body=%s", rec.Code, rec.Body.String())
	}
	accepted := partnerAPIDecode(t, rec)
	if accepted["status"] != "active" || accepted["principal_type"] != "user" || accepted["partner_id"] != paPartner {
		t.Fatalf("accepted membership mismatch: %s", rec.Body.String())
	}
	badAccept := httptest.NewRequest(http.MethodPost, "/v1/partner-admin-invites/accept", strings.NewReader(`{"token":"x","partner_id":"`+paOtherPartner+`"}`))
	badAccept = partnerAPIWithClaims(badAccept, paSeller, paAccount, false, false, "")
	if rec := do(badAccept); rec.Code != http.StatusBadRequest {
		t.Fatalf("accept payload partner_id must be rejected: status=%d", rec.Code)
	}

	// Revoke invite enforces scope; cross-partner revoke is forbidden.
	if rec := do(partnerAdminReq(http.MethodPost, "/v1/partner-admin-invites/"+otherInviteID+"/revoke", `{"reason":"cross"}`)); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-partner revoke status=%d body=%s", rec.Code, rec.Body.String())
	}
	createAgain := do(partnerAdminReq(http.MethodPost, "/v1/partner-admin-invites", `{"email":"revoke@example.com"}`))
	if createAgain.Code != http.StatusCreated {
		t.Fatalf("second invite status=%d body=%s", createAgain.Code, createAgain.Body.String())
	}
	revokeID := partnerAPIDecode(t, createAgain)["id"].(string)
	rec = do(partnerAdminReq(http.MethodPost, "/v1/partner-admin-invites/"+revokeID+"/revoke", `{"reason":"compromised"}`))
	if rec.Code != http.StatusOK || partnerAPIDecode(t, rec)["status"] != "revoked" {
		t.Fatalf("revoke status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Reads are scoped; query partner_id authority selector rejected.
	if rec := do(partnerAdminReq(http.MethodGet, "/v1/partner-admin-invites", "")); rec.Code != http.StatusOK {
		t.Fatalf("list invites status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := do(partnerAdminReq(http.MethodGet, "/v1/partner-admin-invites?partner_id="+paOtherPartner, "")); rec.Code != http.StatusBadRequest {
		t.Fatalf("query partner_id on list must be rejected: status=%d", rec.Code)
	}
}

func TestPartnerOnboardingAndContinuityHTTPAuthority(t *testing.T) {
	ctx, pool, st := partnerAPIPool(t)
	seedPartnerAPIBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	// Seed a customer tenant owned by Partner One for continuity.
	otherTenant := partnerAPIUUID(t)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenants (id, name, slug, app_id, partner_id, active, access_state, sales_blocked)
		VALUES ($1::uuid, 'Continuity Customer', 'continuity-customer', $2::uuid, $3::uuid, true, 'active', false)`,
		otherTenant, paApp, paPartner); err != nil {
		t.Fatal(err)
	}
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountPartnerOnboarding(mux, api.PartnerOnboardingHTTPOptions{Now: func() time.Time { return now }})
	h.MountPartnerContinuity(mux, api.PartnerOnboardingHTTPOptions{Now: func() time.Time { return now }})
	do := func(req *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	onboardBody := `{"partner_name":"New Partner","partner_slug":"new-partner","erp_module_key":"school","admin_name":"Admin","admin_email":"admin@example.com","package_versions":[{"package_version_ref":"school-v1","package_key":"school","snapshot_digest":"` + strings.Repeat("a", 64) + `","module_keys":["school"],"currency":"INR"}],"site_theme_version_id":"0198f1a4-7c0e-7f10-8000-000000000999","branding":{"company_name":"New"},"domains":[{"hostname":"partners.new.test","purpose":"marketing","primary":true,"ownership_evidence_ref":"ev-1"}]}`
	if rec := do(httptest.NewRequest(http.MethodPost, "/v1/platform/partner-onboardings", strings.NewReader(onboardBody))); rec.Code != http.StatusUnauthorized {
		t.Fatalf("onboarding missing claims status=%d", rec.Code)
	}
	nonAdmin := httptest.NewRequest(http.MethodPost, "/v1/platform/partner-onboardings", strings.NewReader(onboardBody))
	nonAdmin = partnerAPIWithClaims(nonAdmin, paSeller, paAccount, false, true, paPartner)
	if rec := do(nonAdmin); rec.Code != http.StatusForbidden {
		t.Fatalf("onboarding non-platform status=%d body=%s", rec.Code, rec.Body.String())
	}
	withAuthority := httptest.NewRequest(http.MethodPost, "/v1/platform/partner-onboardings", strings.NewReader(strings.TrimSuffix(onboardBody, "}")+`,"tenant_id":"`+paCustomer+`"}`))
	withAuthority = partnerAPIWithClaims(withAuthority, "", paAccount, true, false, "")
	if rec := do(withAuthority); rec.Code != http.StatusBadRequest {
		t.Fatalf("onboarding payload tenant_id status=%d body=%s", rec.Code, rec.Body.String())
	}
	create := httptest.NewRequest(http.MethodPost, "/v1/platform/partner-onboardings", strings.NewReader(onboardBody))
	create = partnerAPIWithClaims(create, "", paAccount, true, false, "")
	rec := do(create)
	if rec.Code != http.StatusCreated {
		t.Fatalf("onboarding create status=%d body=%s", rec.Code, rec.Body.String())
	}
	if partnerAPIDecode(t, rec)["status"] != "draft" || partnerAPIDecode(t, rec)["partner_id"] == "" {
		t.Fatalf("onboarding response mismatch: %s", rec.Body.String())
	}

	// Continuity requires trusted tenant + partner claims and rejects payload
	// authority selectors.
	cmd := partnerAPIUUID(t)
	contBody := `{"command_id":"` + cmd + `","customer_ref":"` + otherTenant + `","action":"suspend","evidence_ref":"ev:1","reason":"past due"}`
	missingScope := httptest.NewRequest(http.MethodPost, "/v1/internal/partner-customers/continuity", strings.NewReader(contBody))
	missingScope.Header.Set("Idempotency-Key", cmd)
	missingScope = partnerAPIWithClaims(missingScope, paSeller, paAccount, false, false, "")
	if rec := do(missingScope); rec.Code != http.StatusForbidden {
		t.Fatalf("continuity missing partner scope status=%d body=%s", rec.Code, rec.Body.String())
	}
	payloadAuthority := httptest.NewRequest(http.MethodPost, "/v1/internal/partner-customers/continuity",
		strings.NewReader(strings.TrimSuffix(contBody, "}")+`,"partner_id":"`+paOtherPartner+`"}`))
	payloadAuthority.Header.Set("Idempotency-Key", cmd)
	payloadAuthority = partnerAPIWithClaims(payloadAuthority, paCustomer, paAccount, false, false, paPartner)
	if rec := do(payloadAuthority); rec.Code != http.StatusBadRequest {
		t.Fatalf("continuity payload partner_id status=%d body=%s", rec.Code, rec.Body.String())
	}
	apply := httptest.NewRequest(http.MethodPost, "/v1/internal/partner-customers/continuity", strings.NewReader(contBody))
	apply.Header.Set("Idempotency-Key", cmd)
	apply = partnerAPIWithClaims(apply, paCustomer, paAccount, false, false, paPartner)
	rec = do(apply)
	if rec.Code != http.StatusOK {
		t.Fatalf("continuity apply status=%d body=%s", rec.Code, rec.Body.String())
	}
	receipt := partnerAPIDecode(t, rec)
	if receipt["status"] != "suspended" || receipt["digest"] == "" {
		t.Fatalf("continuity receipt mismatch: %s", rec.Body.String())
	}
	verify := httptest.NewRequest(http.MethodGet, "/v1/internal/partner-customers/continuity/"+cmd, nil)
	verify = partnerAPIWithClaims(verify, otherTenant, paAccount, false, false, paPartner)
	rec = do(verify)
	if rec.Code != http.StatusOK || partnerAPIDecode(t, rec)["action"] != "suspend" {
		t.Fatalf("continuity verify status=%d body=%s", rec.Code, rec.Body.String())
	}
	wrongPartner := httptest.NewRequest(http.MethodGet, "/v1/internal/partner-customers/continuity/"+cmd, nil)
	wrongPartner = partnerAPIWithClaims(wrongPartner, otherTenant, paAccount, false, false, paOtherPartner)
	if rec := do(wrongPartner); rec.Code != http.StatusNotFound {
		t.Fatalf("continuity cross-partner verify status=%d body=%s", rec.Code, rec.Body.String())
	}
	badQuery := httptest.NewRequest(http.MethodGet, "/v1/internal/partner-customers/continuity/"+cmd+"?tenant_id="+otherTenant, nil)
	badQuery = partnerAPIWithClaims(badQuery, otherTenant, paAccount, false, false, paPartner)
	if rec := do(badQuery); rec.Code != http.StatusBadRequest {
		t.Fatalf("continuity query tenant_id status=%d", rec.Code)
	}
}
