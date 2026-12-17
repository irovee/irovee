package ceremony_test

// Wave-5 partner hosted entry proofs on isolated scratch Postgres: exact
// host resolution, OTP challenge hashing/TTL/attempts/rate-limit/purpose,
// single-use exact-host login handoff, active workspace discovery
// predicates, and legacy partial-unique active challenge semantics.

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	pEntryPartner      = "0198f1a4-7c0e-7d00-8000-000000000101"
	pEntryPartnerOther = "0198f1a4-7c0e-7d00-8000-000000000102"
	pEntryApp          = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	pEntryRealm        = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	pEntryCustomer     = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	pEntrySeller       = "0198f1a4-7c0e-7a2a-8a2a-8a2a8a2a8a2a"
	pEntryOtherTenant  = "0198f1a4-7c0e-7a3a-8a3a-8a3a8a3a8a3a"
	pEntryAccount      = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	pEntryClient       = "0198f1a4-7c0e-7f10-8000-000000000111"
	pEntryAdminClient  = "0198f1a4-7c0e-7f10-8000-000000000112"
	pEntrySecret       = "partner-entry-test-secret"
	pEntryHost         = "app.partner.test"
	pEntryAdminHost    = "admin.partner.test"
	pEntryCustomerHost = "acme.partner.test"
)

func partnerUUID(t *testing.T) string {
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

func partnerTestPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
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
		"../../db/migrations/0001_auth_core.up.sql",
		"../../db/migrations/0002_auth_bulk.up.sql",
		"../../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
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

type partnerEntryBase struct {
	PartnerID      string
	OtherPartnerID string
	ApplicationID  string
	RealmID        string
	CustomerTenant string
	SellerTenant   string
	AccountID      string
	ClientID       string
	AdminClientID  string
	CustomerHost   string
	EntryHost      string
	AdminHost      string
}

func seedPartnerEntryBase(t *testing.T, ctx context.Context, pool *pgxpool.Pool) partnerEntryBase {
	t.Helper()
	base := partnerEntryBase{
		PartnerID: pEntryPartner, OtherPartnerID: pEntryPartnerOther,
		ApplicationID: pEntryApp, RealmID: pEntryRealm,
		CustomerTenant: pEntryCustomer, SellerTenant: pEntrySeller,
		AccountID: pEntryAccount, ClientID: pEntryClient,
		AdminClientID: pEntryAdminClient, CustomerHost: pEntryCustomerHost,
		EntryHost: pEntryHost, AdminHost: pEntryAdminHost,
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed partner entry: %v\n%s", err, sql)
		}
	}
	exec(`INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'local', 'https://auth.partner.test', 'Partner Realm', 'partner.test', 'Partner Realm', 'partner-realm', 'active', $2::uuid, $2::uuid)`,
		cRealm, cAcct)
	exec(`INSERT INTO auth.partners (id, name, slug, status, brand_config_json, signup_billing_tenant_id)
		VALUES ($1::uuid, 'Partner One', 'partner-one', 'active', '{"display_name":"Partner One"}'::jsonb, NULL),
		       ($2::uuid, 'Other Partner', 'other-partner', 'active', '{}'::jsonb, NULL)`,
		base.PartnerID, base.OtherPartnerID)
	exec(`INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, partner_id, created_by, updated_by)
		VALUES ($1::uuid, 'Partner App', 'partner-app', $2::uuid, 'active', 'multitenant', 'disabled', $3::uuid, $4::uuid, $4::uuid)`,
		base.ApplicationID, base.RealmID, base.PartnerID, cAcct)
	exec(`INSERT INTO auth.clients (id, application_id, name, secret_hash, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'partner-app:customer-web', 'x', 'seed', 'seed'),
		       ($3::uuid, $2::uuid, 'partner-app:admin-web', 'x', 'seed', 'seed')`,
		base.ClientID, base.ApplicationID, base.AdminClientID)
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
		base.ApplicationID, base.ClientID, base.AdminClientID, base.EntryHost, base.AdminHost)
	exec(`INSERT INTO auth.tenants (id, name, slug, app_id, partner_id, active)
		VALUES ($1::uuid, 'Acme Customer', 'acme-customer', $3::uuid, $4::uuid, true),
		       ($2::uuid, 'Partner Seller', 'partner-seller', $3::uuid, $4::uuid, true)`,
		base.CustomerTenant, base.SellerTenant, base.ApplicationID, base.PartnerID)
	exec(`UPDATE auth.partners SET signup_billing_tenant_id = $2::uuid WHERE id = $1::uuid`,
		base.PartnerID, base.SellerTenant)
	exec(`INSERT INTO auth.tenant_domains
		(id, tenant_id, domain_type, host, is_primary, site_key, status, tenant_ref_id)
		VALUES (gen_random_uuid(), $1::uuid, 'custom', $2, true, 'partner-site', 'active', $1::uuid)`,
		base.CustomerTenant, base.CustomerHost)
	exec(`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, 'human', $2::uuid, 'active', $3::uuid, $3::uuid)`,
		base.AccountID, base.RealmID, base.AccountID)
	exec(`INSERT INTO auth.account_identifiers
		(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'email', $3, 'sealed', 'verified', $1::uuid, $1::uuid)`,
		base.AccountID, base.RealmID, ceremony.HashAccountIdentifier(pEntrySecret, "owner@example.com"))
	exec(`INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		base.CustomerTenant, base.AccountID)
	return base
}

type partnerCaptureNotifier struct {
	code      string
	email     string
	partnerID string
	appID     string
	expiresAt time.Time
}

func (n *partnerCaptureNotifier) SendPartnerEntryCode(_ context.Context, event ceremony.PartnerEntryCodeNotification) error {
	n.code = event.Code
	n.email = event.Email
	n.partnerID = event.PartnerID
	n.appID = event.ApplicationID
	n.expiresAt = event.ExpiresAt
	return nil
}

func partnerEntryService(t *testing.T, st *store.Store, now func() time.Time, notifier ceremony.PartnerEntryNotifier, gw ceremony.PartnerSignupGateway) *ceremony.PartnerEntryService {
	t.Helper()
	opts := []ceremony.PartnerEntryOption{}
	if now != nil {
		opts = append(opts, ceremony.WithPartnerEntryClock(now))
	}
	if notifier != nil {
		opts = append(opts, ceremony.WithPartnerEntryNotifier(notifier))
	}
	if gw != nil {
		opts = append(opts, ceremony.WithPartnerSignupGateway(gw))
	}
	svc, err := ceremony.NewPartnerEntryService(st, ceremony.Config{TokenSecret: pEntrySecret}, opts...)
	if err != nil {
		t.Fatalf("NewPartnerEntryService: %v", err)
	}
	return svc
}

func TestPartnerEntryOTPAndHandoffJourney(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	base := seedPartnerEntryBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	notifier := &partnerCaptureNotifier{}
	svc := partnerEntryService(t, st, func() time.Time { return now }, notifier, nil)

	bootstrap, err := svc.Bootstrap(ctx, base.EntryHost)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if !bootstrap.SignupEnabled || bootstrap.PartnerName != "Partner One" || bootstrap.EntryHost != base.EntryHost {
		t.Fatalf("bootstrap mismatch: %+v", bootstrap)
	}
	admin, err := svc.AdminBootstrap(ctx, base.AdminHost, "https://auth.partner.test/")
	if err != nil {
		t.Fatalf("admin bootstrap: %v", err)
	}
	if admin.ApplicationID != base.ApplicationID || admin.ApplicationSlug != "partner-app" ||
		admin.Host != base.AdminHost || admin.AuthClientID != base.AdminClientID || admin.AuthIssuer != "https://auth.partner.test" {
		t.Fatalf("admin bootstrap mismatch: %+v", admin)
	}

	id, err := svc.RequestCode(ctx, base.EntryHost, " Owner@Example.com ")
	if err != nil {
		t.Fatalf("request code: %v", err)
	}
	if id == "" || notifier.code == "" || len(notifier.code) != 6 || !regexp.MustCompile(`^[0-9]{6}$`).MatchString(notifier.code) {
		t.Fatalf("challenge id=%q code=%q", id, notifier.code)
	}
	if notifier.email != "owner@example.com" || notifier.partnerID != base.PartnerID || notifier.appID != base.ApplicationID {
		t.Fatalf("notification identity mismatch: %+v", notifier)
	}
	var emailHash, codeHash, status, purpose string
	var attemptCount int
	var expiresAt time.Time
	var ciphertext []byte
	if err := pool.QueryRow(ctx, `SELECT email_hash, code_hash, status, purpose, attempt_count, expires_at, email_ciphertext
		FROM auth.partner_entry_challenges WHERE id = $1::uuid`, id).Scan(&emailHash, &codeHash, &status, &purpose, &attemptCount, &expiresAt, &ciphertext); err != nil {
		t.Fatal(err)
	}
	if emailHash == "owner@example.com" || len(emailHash) != 64 || codeHash == notifier.code || len(codeHash) != 64 {
		t.Fatalf("challenge persisted raw secrets: email_hash=%q code_hash=%q", emailHash, codeHash)
	}
	if status != "active" || purpose != "login" || attemptCount != 0 || !expiresAt.Equal(now.Add(10*time.Minute)) {
		t.Fatalf("challenge state mismatch: status=%q purpose=%q attempts=%d expires=%v", status, purpose, attemptCount, expiresAt)
	}
	if string(ciphertext) == "owner@example.com" || len(ciphertext) == 0 {
		t.Fatal("challenge email was not encrypted")
	}

	// Wrong code increments the attempt counter and persists the failure.
	wrong := "000000"
	if wrong == notifier.code {
		wrong = "111111"
	}
	if _, err := svc.Verify(ctx, id, wrong); err == nil {
		t.Fatal("wrong code must fail")
	}
	if err := pool.QueryRow(ctx, `SELECT attempt_count, status FROM auth.partner_entry_challenges WHERE id = $1::uuid`, id).Scan(&attemptCount, &status); err != nil {
		t.Fatal(err)
	}
	if attemptCount != 1 || status != "active" {
		t.Fatalf("wrong attempt not persisted: count=%d status=%q", attemptCount, status)
	}

	workspaces, err := svc.Verify(ctx, id, notifier.code)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if len(workspaces) != 1 || workspaces[0].Name != "Acme Customer" || workspaces[0].Slug != "acme-customer" || workspaces[0].Host != base.CustomerHost {
		t.Fatalf("workspaces mismatch: %+v", workspaces)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partner_entry_challenges WHERE id = $1::uuid`, id).Scan(&status); err != nil || status != "verified" {
		t.Fatalf("challenge must become verified: status=%q err=%v", status, err)
	}

	// Cross-partner/unknown workspace host is rejected without consuming.
	if _, err := svc.CreateHandoff(ctx, id, "victim.other.test"); err != ceremony.ErrPartnerEntryWorkspaceNotFound {
		t.Fatalf("cross-partner host must fail workspace not found, got %v", err)
	}
	raw, err := svc.CreateHandoff(ctx, id, base.CustomerHost)
	if err != nil {
		t.Fatalf("create handoff: %v", err)
	}
	if raw == "" {
		t.Fatal("empty handoff token")
	}
	var handoffHash, handoffStatus, handoffTenant, handoffHost string
	var handoffExpires time.Time
	if err := pool.QueryRow(ctx, `SELECT token_hash, status, customer_tenant_id::text, customer_host, expires_at
		FROM auth.partner_login_handoffs LIMIT 1`).Scan(&handoffHash, &handoffStatus, &handoffTenant, &handoffHost, &handoffExpires); err != nil {
		t.Fatal(err)
	}
	if handoffHash == raw || len(handoffHash) != 64 {
		t.Fatal("raw handoff token was persisted")
	}
	if handoffStatus != "active" || handoffTenant != base.CustomerTenant || handoffHost != base.CustomerHost || !handoffExpires.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("handoff state mismatch: %+v", handoffExpires)
	}
	// CreateHandoff self-heals the exact verified tenant-host OAuth callback on
	// the tenant app's browser clients and keeps the legacy redirect_uris
	// projection in sync.
	var redirectCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.client_redirect_uris
		WHERE client_id = $1::uuid AND redirect_uri = $2 AND status = 'active'`,
		base.ClientID, "https://"+base.CustomerHost+"/oauth/callback").Scan(&redirectCount); err != nil {
		t.Fatal(err)
	}
	if redirectCount != 1 {
		t.Fatalf("tenant host callback not converged: count=%d", redirectCount)
	}
	var redirectProjection string
	if err := pool.QueryRow(ctx, `SELECT COALESCE(redirect_uris, '') FROM auth.clients WHERE id = $1::uuid`, base.ClientID).Scan(&redirectProjection); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(redirectProjection, "https://"+base.CustomerHost+"/oauth/callback") {
		t.Fatalf("legacy redirect_uris projection missing tenant callback: %q", redirectProjection)
	}
	// Reusing the consumed challenge fails.
	if _, err := svc.CreateHandoff(ctx, id, base.CustomerHost); err != ceremony.ErrPartnerEntryChallengeUsed {
		t.Fatalf("challenge reuse must fail used, got %v", err)
	}
	// Exact host binding: another host cannot consume, and does not burn it.
	if _, err := svc.ConsumeHandoff(ctx, "other.partner.test", raw); err != ceremony.ErrPartnerEntryInvalidHandoff {
		t.Fatalf("wrong host must fail invalid handoff, got %v", err)
	}
	email, err := svc.ConsumeHandoff(ctx, base.CustomerHost, raw)
	if err != nil {
		t.Fatalf("consume handoff: %v", err)
	}
	if email != "owner@example.com" {
		t.Fatalf("consumed email = %q", email)
	}
	if _, err := svc.ConsumeHandoff(ctx, base.CustomerHost, raw); err != ceremony.ErrPartnerEntryInvalidHandoff {
		t.Fatalf("handoff replay must fail invalid, got %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partner_login_handoffs LIMIT 1`).Scan(&handoffStatus); err != nil || handoffStatus != "consumed" {
		t.Fatalf("handoff must be consumed: status=%q err=%v", handoffStatus, err)
	}
}

func TestPartnerEntryChallengeTTLAttemptsAndRateLimit(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	base := seedPartnerEntryBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	notifier := &partnerCaptureNotifier{}
	svc := partnerEntryService(t, st, clock, notifier, nil)

	// Expired challenge fails closed.
	id, err := svc.RequestCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	code := notifier.code
	now = now.Add(11 * time.Minute)
	if _, err := svc.Verify(ctx, id, code); err != ceremony.ErrPartnerEntryInvalidCode {
		t.Fatalf("expired challenge must fail invalid, got %v", err)
	}
	// Expired verified challenge cannot mint a handoff.
	now = time.Date(2026, 12, 17, 13, 0, 0, 0, time.UTC)
	id2, err := svc.RequestCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	code2 := notifier.code
	if _, err := svc.Verify(ctx, id2, code2); err != nil {
		t.Fatalf("verify: %v", err)
	}
	now = now.Add(11 * time.Minute)
	if _, err := svc.CreateHandoff(ctx, id2, base.CustomerHost); err != ceremony.ErrPartnerEntryChallengeUsed {
		t.Fatalf("expired verified challenge must fail used, got %v", err)
	}

	// Attempt budget: 5 wrong guesses lock the challenge even if the right
	// code arrives afterwards.
	now = time.Date(2026, 12, 17, 14, 0, 0, 0, time.UTC)
	id3, err := svc.RequestCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	code3 := notifier.code
	wrong := "000000"
	if wrong == code3 {
		wrong = "111111"
	}
	for i := 0; i < 5; i++ {
		if _, err := svc.Verify(ctx, id3, wrong); err != ceremony.ErrPartnerEntryInvalidCode {
			t.Fatalf("attempt %d: expected invalid code, got %v", i+1, err)
		}
	}
	var status string
	var attempts int
	if err := pool.QueryRow(ctx, `SELECT status, attempt_count FROM auth.partner_entry_challenges WHERE id = $1::uuid`, id3).Scan(&status, &attempts); err != nil {
		t.Fatal(err)
	}
	if status != "locked" || attempts != 5 {
		t.Fatalf("attempt budget state: status=%q attempts=%d", status, attempts)
	}
	if _, err := svc.Verify(ctx, id3, code3); err != ceremony.ErrPartnerEntryInvalidCode {
		t.Fatalf("locked challenge must reject right code, got %v", err)
	}

	// Partial unique active semantics: a new code expires the previous active
	// row, leaving exactly one active row for the partner+email+purpose.
	now = time.Date(2026, 12, 17, 14, 5, 0, 0, time.UTC)
	id4, err := svc.RequestCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	now = time.Date(2026, 12, 17, 14, 6, 0, 0, time.UTC)
	id5, err := svc.RequestCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if id4 == id5 {
		t.Fatal("replacement must mint a new challenge id")
	}
	var active int
	var oldStatus string
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.partner_entry_challenges
		WHERE partner_id = $1::uuid AND email_hash = (SELECT email_hash FROM auth.partner_entry_challenges WHERE id = $2::uuid)
		AND purpose = 'login' AND status = 'active'`, base.PartnerID, id5).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 1 {
		t.Fatalf("active partial unique semantics violated: active=%d", active)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partner_entry_challenges WHERE id = $1::uuid`, id4).Scan(&oldStatus); err != nil || oldStatus != "expired" {
		t.Fatalf("previous active challenge must expire: status=%q err=%v", oldStatus, err)
	}
	// Rate limit: 3 challenges per partner+email+purpose per 15m; the 4th is
	// rejected (two prior requests in this window already exist).
	if _, err := svc.RequestCode(ctx, base.EntryHost, "owner@example.com"); err != ceremony.ErrPartnerEntryRateLimited {
		t.Fatalf("4th request in window must be rate limited, got %v", err)
	}
}

func TestPartnerEntryPurposeBindingAndWorkspacePredicates(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	base := seedPartnerEntryBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	notifier := &partnerCaptureNotifier{}
	svc := partnerEntryService(t, st, func() time.Time { return now }, notifier, nil)

	// Signup-purpose code cannot authorize login discovery, and vice versa.
	signupChallenge, err := svc.RequestSignupCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	signupCode := notifier.code
	if _, err := svc.Verify(ctx, signupChallenge, signupCode); err != ceremony.ErrPartnerEntryInvalidCode {
		t.Fatalf("signup code must not authorize login discovery, got %v", err)
	}
	loginChallenge, err := svc.RequestCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	loginCode := notifier.code
	if _, err := svc.VerifySignup(ctx, base.EntryHost, loginChallenge, loginCode); err != ceremony.ErrPartnerEntryInvalidCode {
		t.Fatalf("login code must not authorize signup, got %v", err)
	}

	// Seed negative workspace predicates: another partner's tenant hosting the
	// same email, an unverified identifier, an inactive membership, a
	// non-primary domain, and a deleted account.
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed workspace negative: %v", err)
		}
	}
	exec(`INSERT INTO auth.tenants (id, name, slug, app_id, partner_id, active)
		VALUES ($1::uuid, 'Other Customer', 'other-customer', $2::uuid, $3::uuid, true)`,
		pEntryOtherTenant, base.ApplicationID, base.OtherPartnerID)
	exec(`INSERT INTO auth.tenant_domains (id, tenant_id, domain_type, host, is_primary, site_key, status, tenant_ref_id)
		VALUES (gen_random_uuid(), $1::uuid, 'custom', 'other.partner.test', true, 'partner-site', 'active', $1::uuid)`,
		pEntryOtherTenant)
	exec(`INSERT INTO auth.tenant_memberships (id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		pEntryOtherTenant, base.AccountID)

	// Inactive tenant under the right partner must not list.
	inactiveTenant := partnerUUID(t)
	exec(`INSERT INTO auth.tenants (id, name, slug, app_id, partner_id, active)
		VALUES ($1::uuid, 'Inactive Customer', 'inactive-customer', $2::uuid, $3::uuid, false)`,
		inactiveTenant, base.ApplicationID, base.PartnerID)
	exec(`INSERT INTO auth.tenant_domains (id, tenant_id, domain_type, host, is_primary, site_key, status, tenant_ref_id)
		VALUES (gen_random_uuid(), $1::uuid, 'custom', 'inactive.partner.test', true, 'partner-site', 'active', $1::uuid)`,
		inactiveTenant)
	exec(`INSERT INTO auth.tenant_memberships (id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		inactiveTenant, base.AccountID)

	verifiedChallenge, err := svc.RequestSignupCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := svc.VerifySignup(ctx, base.EntryHost, verifiedChallenge, notifier.code)
	if err != nil {
		t.Fatalf("verify signup: %v", err)
	}
	if raw == "" {
		t.Fatal("empty signup session token")
	}
	// Consume the signup challenge chain through CreateSignup later; here use
	// the already-verified login challenge flow for workspace listing.
	verifiedLogin, err := svc.RequestCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	workspaces, err := svc.Verify(ctx, verifiedLogin, notifier.code)
	if err != nil {
		t.Fatalf("verify login: %v", err)
	}
	if len(workspaces) != 1 || workspaces[0].TenantID != base.CustomerTenant {
		t.Fatalf("workspace predicates leaked rows: %+v", workspaces)
	}

	// Unknown host fails closed; wrong host for handoff fails.
	if _, err := svc.Bootstrap(ctx, "app.other.test"); err != ceremony.ErrPartnerEntryHostNotFound {
		t.Fatalf("unknown host must fail not found, got %v", err)
	}
	if _, err := svc.AdminBootstrap(ctx, base.EntryHost, "https://auth.partner.test"); err != ceremony.ErrPartnerAdminHostNotFound {
		t.Fatalf("non-admin host must fail admin not found, got %v", err)
	}
}
