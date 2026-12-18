package ceremony

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	samlRealmID    = "0198f1a4-7c0e-7c31-8c31-8c318c318c31"
	samlAppID      = "0198f1a4-7c0e-7b31-8b31-8b318b318b31"
	samlAppOtherID = "0198f1a4-7c0e-7b32-8b32-8b328b328b32"
	samlTenant1ID  = "0198f1a4-7c0e-7a31-8a31-8a318a318a31"
	samlTenant2ID  = "0198f1a4-7c0e-7a32-8a32-8a328a328a32"
	samlClientID   = "0198f1a4-7c0e-7e31-8e31-8e318e318e31"
	samlClient2ID  = "0198f1a4-7c0e-7e32-8e32-8e328e328e32"
	samlAccount1ID = "0198f1a4-7c0e-7d31-8d31-8d318d318d31"
	samlAccount2ID = "0198f1a4-7c0e-7d32-8d32-8d328d328d32"
	samlSubjectID  = "0198f1a4-7c0e-7f31-8f31-8f318f318f31"
	samlRedirect   = "https://app.example.test/callback"
	samlACSURL     = "https://sp.example.test/saml/acs"
	samlSPEntityID = "https://sp.example.test/saml/metadata"
)

type samlTestClock struct {
	now time.Time
}

type samlFlowFixture struct {
	ctx         context.Context
	pool        *pgxpool.Pool
	st          *store.Store
	secret      string
	clock       *samlTestClock
	signer      *samlTestSigner
	settings    map[string]SAMLConnectionSettings
	svc         *SAMLService
	identitySvc *IdentityConnectionService
	providerSvc *ProviderConnectionService
}

func samlFlowTestPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, mig := range []string{
		"../../db/migrations/0001_auth_core.up.sql",
		"../../db/migrations/0002_auth_bulk.up.sql",
		"../../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
		"../../../../../irovee-ee/modules/auth/db/overlays/0001_add_tenant.up.sql",
		"../../../../../irovee-ee/modules/auth/db/overlays/0002_partner_scope.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatalf("read migration %s: %v", mig, err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	return ctx, pool, store.New(pool)
}

func newSAMLFlowFixture(t *testing.T) *samlFlowFixture {
	t.Helper()
	ctx, pool, st := samlFlowTestPool(t)
	now := samlTestNow
	secret := "saml-flow-test-secret"
	signer := newSAMLTestSigner(t, "rsa", "rsa-sha256", now.Add(-time.Hour), now.Add(24*time.Hour))
	seedStmts := []string{
		`INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'us', 'https://auth.example.test', 'SAML Realm', 'auth.example.test', 'SAML', 'saml-realm', 'active', $1::uuid, $1::uuid, $2, $2)`,
		`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'SAML App', $2::uuid, 'saml-app', 'active', $1::uuid, $1::uuid, $3, $3)`,
		`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'Other SAML App', $2::uuid, 'saml-other-app', 'active', $1::uuid, $1::uuid, $3, $3)`,
		`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'SAML Tenant', 'saml-tenant', true, $2::uuid, $3, $3)`,
		`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'SAML Tenant Two', 'saml-tenant-two', true, $2::uuid, $3, $3)`,
		`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'SAML Client', '', $4, 'authorization_code refresh_token', 'openid profile email', false, false, true, true, 'active', 300, $3, $3)`,
		`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'Other App SAML Client', '', $4, 'authorization_code', 'openid', false, false, true, true, 'active', 300, $3, $3)`,
		`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid, $3, $3)`,
		`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid, $3, $3)`,
	}
	type item struct {
		sql  string
		args []any
	}
	items := []item{
		{seedStmts[0], []any{samlRealmID, now}},
		{seedStmts[1], []any{samlAppID, samlRealmID, now}},
		{seedStmts[2], []any{samlAppOtherID, samlRealmID, now}},
		{seedStmts[3], []any{samlTenant1ID, samlAppID, now}},
		{seedStmts[4], []any{samlTenant2ID, samlAppID, now}},
		{seedStmts[5], []any{samlClientID, samlAppID, samlRedirect, now}},
		{seedStmts[6], []any{samlClient2ID, samlAppOtherID, samlRedirect, now}},
		{seedStmts[7], []any{samlAccount1ID, samlRealmID, now}},
		{seedStmts[8], []any{samlAccount2ID, samlRealmID, now}},
	}
	// Table columns differ in order for clients above; insert explicitly.
	clientStmts := []string{
		`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'SAML Client', '', $3, 'authorization_code refresh_token', 'openid profile email', false, false, true, true, 'active', 300, $4, $4)`,
		`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'Other App SAML Client', '', $3, 'authorization_code', 'openid', false, false, true, true, 'active', 300, $4, $4)`,
	}
	items[5] = item{clientStmts[0], []any{samlClientID, samlAppID, samlRedirect, now}}
	items[6] = item{clientStmts[1], []any{samlClient2ID, samlAppOtherID, samlRedirect, now}}
	for _, it := range items {
		if _, err := pool.Exec(ctx, it.sql, it.args...); err != nil {
			t.Fatalf("seed saml fixture: %v", err)
		}
	}
	emailIdentifiers := []struct {
		accountID string
		email     string
		id        string
	}{
		{samlAccount1ID, "link@link.example.test", "0198f1a4-7c0e-7d41-8d41-8d418d418d41"},
		{samlAccount1ID, "link@disabled.example.test", "0198f1a4-7c0e-7d42-8d42-8d428d428d42"},
		{samlAccount1ID, "link@provider.example.test", "0198f1a4-7c0e-7d43-8d43-8d438d438d43"},
		{samlAccount2ID, "cross@tenant-b.example.test", "0198f1a4-7c0e-7d44-8d44-8d448d448d44"},
	}
	for _, ident := range emailIdentifiers {
		hash := HashAccountIdentifier(secret, ident.email)
		if _, err := pool.Exec(ctx, `INSERT INTO auth.account_identifiers
			(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, verified_at, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'email', $4, 'sealed', 'verified', $5, $2::uuid, $2::uuid, $5, $5)`,
			ident.id, ident.accountID, samlRealmID, hash, now); err != nil {
			t.Fatalf("seed saml email identifier: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.application_memberships
		(id, application_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`,
		"0198f1a4-7c0e-7d51-8d51-8d518d518d51", samlAppID, samlAccount1ID, now); err != nil {
		t.Fatalf("seed saml app membership: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`,
		"0198f1a4-7c0e-7d52-8d52-8d528d528d52", samlTenant1ID, samlAccount1ID, now); err != nil {
		t.Fatalf("seed saml tenant membership: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`,
		"0198f1a4-7c0e-7d53-8d53-8d538d538d53", samlTenant1ID, samlAccount2ID, now); err != nil {
		t.Fatalf("seed saml cross membership: %v", err)
	}
	identitySvc, err := NewIdentityConnectionService(st, Config{TokenSecret: secret})
	if err != nil {
		t.Fatal(err)
	}
	providerSvc, err := NewProviderConnectionService(st, Config{TokenSecret: secret})
	if err != nil {
		t.Fatal(err)
	}
	clock := &samlTestClock{now: samlTestNow}
	settings := map[string]SAMLConnectionSettings{}
	svc, err := NewSAMLService(st, SAMLServiceOptions{
		Config: Config{TokenSecret: secret},
		SettingsResolver: func(_ context.Context, row *store.IdentityConnectionRow) (SAMLConnectionSettings, error) {
			if value, ok := settings[row.ID]; ok {
				return value, nil
			}
			return SAMLConnectionSettings{}, federationErr("federation.connection_invalid", "test SAML settings missing")
		},
		Now: func() time.Time { return clock.now },
	})
	if err != nil {
		t.Fatal(err)
	}
	return &samlFlowFixture{
		ctx: ctx, pool: pool, st: st, secret: secret, clock: clock,
		signer: signer, settings: settings, svc: svc,
		identitySvc: identitySvc, providerSvc: providerSvc,
	}
}

func (f *samlFlowFixture) actor(tenantID string) FederationActor {
	return FederationActor{TenantID: tenantID, ApplicationID: samlAppID, RealmID: samlRealmID, Subject: samlSubjectID}
}

func (f *samlFlowFixture) addConnection(t *testing.T, key, issuer, domain, tenantID string, settings SAMLConnectionSettings) (connID string, effective SAMLConnectionSettings) {
	t.Helper()
	actor := f.actor(tenantID)
	created, err := f.identitySvc.CreateIdentityConnection(f.ctx, actor, IdentityConnectionCreateRequest{
		ConnectionKey: key, Protocol: "saml", Issuer: issuer, ClientID: samlClientID, Status: "active",
	})
	if err != nil {
		t.Fatalf("create SAML identity connection %s: %v", key, err)
	}
	dom, err := f.identitySvc.AddIdentityConnectionDomain(f.ctx, actor, created.ID, domain)
	if err != nil {
		t.Fatalf("add SAML domain %s: %v", domain, err)
	}
	if _, err := f.identitySvc.VerifyIdentityConnectionDomain(f.ctx, actor, created.ID, dom.ID, dom.VerificationToken); err != nil {
		t.Fatalf("verify SAML domain %s: %v", domain, err)
	}
	settings.IdPEntityID = issuer
	if settings.CertificatePEM == "" && len(settings.CertificatesPEM) == 0 {
		settings.CertificatePEM = f.signer.certPEM
	}
	if settings.SSOURL == "" {
		settings.SSOURL = strings.TrimRight(issuer, "/") + "/sso"
	}
	if settings.SPEntityID == "" {
		settings.SPEntityID = samlSPEntityID
	}
	if settings.ACSURL == "" {
		settings.ACSURL = samlACSURL
	}
	if settings.NameIDFormat == "" {
		settings.NameIDFormat = samlNameIDFormatPersistent
	}
	if settings.RedirectOrigins == nil {
		settings.RedirectOrigins = []string{"https://app.example.test"}
	}
	f.settings[created.ID] = settings
	return created.ID, settings
}

func (f *samlFlowFixture) startLogin(t *testing.T, connectionRef, domain string) *SAMLStartResult {
	t.Helper()
	start, err := f.svc.StartLogin(f.ctx, SAMLStartParams{
		ConnectionID: connectionRef, Domain: domain, RedirectURI: samlRedirect, ClientID: samlClientID,
	})
	if err != nil {
		t.Fatalf("start SAML login: %v", err)
	}
	return start
}

func (f *samlFlowFixture) responseXMLForStart(t *testing.T, connID string, settings SAMLConnectionSettings, start *SAMLStartResult, mod func(*samlFixtureConfig)) []byte {
	t.Helper()
	cfg := samlFixtureConfig{
		InResponseTo:    start.RequestID,
		SCDInResponseTo: start.RequestID,
		SignAssertion:   true,
		Signer:          f.signer,
		IssueInstant:    f.clock.now,
		Subject:         "subject-saml-1",
		Email:           "link@link.example.test",
		DisplayName:     "SAML User",
		ResponseID:      "_resp-" + strings.TrimPrefix(start.RequestID, "_"),
		AssertionID:     "_assert-" + strings.TrimPrefix(start.RequestID, "_"),
	}
	if mod != nil {
		mod(&cfg)
	}
	return buildSAMLSignedFixture(t, cfg, settings, f.clock.now)
}

func (f *samlFlowFixture) callback(t *testing.T, relayState string, rawXML []byte) (*FederationCallbackResult, error) {
	t.Helper()
	return f.svc.Callback(f.ctx, SAMLCallbackParams{
		RelayState: relayState, SAMLResponse: base64.StdEncoding.EncodeToString(rawXML),
	})
}

func TestSAMLFlowStartCallbackLinkReplayAndSession(t *testing.T) {
	f := newSAMLFlowFixture(t)
	connID, settings := f.addConnection(t, "workforce-saml", "https://idp-link.example.test", "link.example.test", samlTenant1ID, SAMLConnectionSettings{
		EmailLinking: "verified_existing_user_only", JITProvisioning: false,
	})

	// Start validation failures fail closed.
	if _, err := f.svc.StartLogin(f.ctx, SAMLStartParams{
		ConnectionID: connID, Domain: "not a domain", RedirectURI: samlRedirect, ClientID: samlClientID,
	}); FederationErrorCode(err) != "federation.domain_invalid" {
		t.Fatalf("bad domain err = %v", err)
	}
	if _, err := f.svc.StartLogin(f.ctx, SAMLStartParams{
		ConnectionID: connID, Domain: "other.example.test", RedirectURI: samlRedirect, ClientID: samlClientID,
	}); FederationErrorCode(err) != "federation.domain_not_verified" {
		t.Fatalf("unverified domain err = %v", err)
	}
	if _, err := f.svc.StartLogin(f.ctx, SAMLStartParams{
		ConnectionID: connID, Domain: "link.example.test", RedirectURI: "https://evil.example.test/redirect", ClientID: samlClientID,
	}); FederationErrorCode(err) != "federation.redirect_not_allowed" {
		t.Fatalf("evil redirect err = %v", err)
	}
	if _, err := f.svc.StartLogin(f.ctx, SAMLStartParams{
		ConnectionID: connID, Domain: "link.example.test", RedirectURI: samlRedirect, ClientID: samlClient2ID,
	}); FederationErrorCode(err) != "federation.client_invalid" {
		t.Fatalf("foreign client err = %v", err)
	}
	if _, err := f.svc.StartLogin(f.ctx, SAMLStartParams{
		ConnectionID: "0198f1a4-7c0e-7f99-8f99-8f998f998f99", Domain: "link.example.test",
		RedirectURI: samlRedirect, ClientID: samlClientID,
	}); FederationErrorCode(err) != "federation.connection_not_found" {
		t.Fatalf("unknown connection err = %v", err)
	}

	// Start by connection key (not id) works and emits a valid Redirect AuthnRequest.
	start := f.startLogin(t, "workforce-saml", "Link.Example.Test.")
	parsedURL, err := url.Parse(start.AuthorizationURL)
	if err != nil {
		t.Fatalf("parse authorization URL: %v", err)
	}
	if parsedURL.Scheme != "https" || parsedURL.Host != "idp-link.example.test" || parsedURL.Path != "/sso" {
		t.Fatalf("authorization URL = %s", start.AuthorizationURL)
	}
	query := parsedURL.Query()
	if query.Get("RelayState") != start.RelayState || start.RelayState != start.State || start.RelayState == "" {
		t.Fatalf("RelayState mismatch: %+v", start)
	}
	compressed, err := base64.StdEncoding.DecodeString(query.Get("SAMLRequest"))
	if err != nil {
		t.Fatalf("decode SAMLRequest: %v", err)
	}
	inflate := flate.NewReader(bytes.NewReader(compressed))
	requestXML, err := io.ReadAll(inflate)
	_ = inflate.Close()
	if err != nil {
		t.Fatalf("inflate SAMLRequest: %v", err)
	}
	reqDoc, err := parseSAMLXML(requestXML, samlXMLLimits{})
	if err != nil {
		t.Fatalf("parse AuthnRequest: %v", err)
	}
	if reqDoc.Root.Local != "AuthnRequest" || reqDoc.Root.Space != samlXMLNSProtocol {
		t.Fatalf("AuthnRequest root = %+v", reqDoc.Root)
	}
	if gotID, _ := reqDoc.Root.attr("ID"); gotID != start.RequestID {
		t.Fatalf("AuthnRequest ID = %q want %q", gotID, start.RequestID)
	}
	if gotIssuer, _ := reqDoc.Root.directChildren(samlXMLNSAssertion, "Issuer")[0].trimmedText(); gotIssuer != samlSPEntityID {
		t.Fatalf("AuthnRequest issuer = %q", gotIssuer)
	}

	// Happy path links account1 and issues a session validated through ceremony helpers.
	raw := f.responseXMLForStart(t, connID, settings, start, nil)
	result, err := f.callback(t, start.RelayState, raw)
	if err != nil {
		t.Fatalf("SAML callback: %v", err)
	}
	if result.AccountID != samlAccount1ID || !result.Linked || result.JITProvisioned ||
		result.ConnectionID != connID || result.ConnectionKind != "identity" ||
		result.TenantID != samlTenant1ID || result.ContextType != "tenant" ||
		result.Pair.SessionToken == "" || result.Pair.RefreshToken == "" {
		t.Fatalf("callback result = %+v", result)
	}
	tx, err := f.pool.Begin(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := ValidateSessionToken(f.ctx, f.st, tx, Config{TokenSecret: f.secret}, result.Pair.SessionToken, f.clock.now.Add(time.Minute))
	_ = tx.Rollback(f.ctx)
	if err != nil {
		t.Fatalf("validate issued session: %v", err)
	}
	if sess.AccountID != samlAccount1ID || sess.TenantID != samlTenant1ID || sess.AuthMethods["methods"] == nil {
		t.Fatalf("session = %+v", sess)
	}
	fedRepo := store.NewFederatedIdentityRepository(f.st)
	subjectHash, err := HashFederationSubject(f.secret, connID, "subject-saml-1")
	if err != nil {
		t.Fatal(err)
	}
	link, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, samlRealmID, connID, subjectHash, false)
	if err != nil || link == nil || link.AccountID != samlAccount1ID || link.Status != "active" {
		t.Fatalf("federated identity link = %+v err=%v", link, err)
	}

	// Replay of the consumed RelayState is rejected.
	if _, err := f.callback(t, start.RelayState, raw); FederationErrorCode(err) != "federation.state_replayed" {
		t.Fatalf("relay state replay err = %v", err)
	}
	if _, err := f.callback(t, "not-a-real-state", raw); FederationErrorCode(err) != "federation.state_invalid" {
		t.Fatalf("unknown relay state err = %v", err)
	}
	if _, err := f.svc.Callback(f.ctx, SAMLCallbackParams{SAMLResponse: base64.StdEncoding.EncodeToString(raw)}); FederationErrorCode(err) != "federation.saml_unsolicited_denied" {
		t.Fatalf("missing relay state err = %v", err)
	}

	// Assertion replay under a fresh request state is rejected.
	second := f.startLogin(t, connID, "link.example.test")
	replayRaw := f.responseXMLForStart(t, connID, settings, second, func(c *samlFixtureConfig) {
		c.AssertionID = "_assert-" + strings.TrimPrefix(start.RequestID, "_")
	})
	if _, err := f.callback(t, second.RelayState, replayRaw); FederationErrorCode(err) != "federation.saml_replay" {
		t.Fatalf("assertion replay err = %v", err)
	}

	// Unknown/invalid request binding and expired state rejection.
	third := f.startLogin(t, connID, "link.example.test")
	badBind := f.responseXMLForStart(t, connID, settings, third, func(c *samlFixtureConfig) {
		c.InResponseTo = "_other-request"
		c.SCDInResponseTo = "_other-request"
	})
	if _, err := f.callback(t, third.RelayState, badBind); FederationErrorCode(err) != "federation.saml_inresponse_mismatch" {
		t.Fatalf("inresponseto mismatch err = %v", err)
	}
	expiring := f.startLogin(t, connID, "link.example.test")
	f.clock.now = samlTestNow.Add(11 * time.Minute)
	expiredRaw := f.responseXMLForStart(t, connID, settings, expiring, nil)
	if _, err := f.callback(t, expiring.RelayState, expiredRaw); FederationErrorCode(err) != "federation.state_expired" {
		t.Fatalf("expired state err = %v", err)
	}
	f.clock.now = samlTestNow

	// Unverified email and cross-tenant denial also fail closed through ceremony.
	unverified := f.startLogin(t, connID, "link.example.test")
	unverifiedRaw := f.responseXMLForStart(t, connID, settings, unverified, func(c *samlFixtureConfig) {
		c.EmailVerifiedValue = "false"
	})
	if _, err := f.callback(t, unverified.RelayState, unverifiedRaw); FederationErrorCode(err) != "federation.email_unverified" {
		t.Fatalf("unverified email err = %v", err)
	}
}

func TestSAMLFlowJITDisabledEnabledEmailLinkingAndCrossTenant(t *testing.T) {
	f := newSAMLFlowFixture(t)
	jitOffID, jitOffSettings := f.addConnection(t, "saml-jit-off", "https://idp-jitoff.example.test", "jitoff.example.test", samlTenant1ID, SAMLConnectionSettings{
		EmailLinking: "verified_existing_user_only", JITProvisioning: false,
	})
	jitOnID, jitOnSettings := f.addConnection(t, "saml-jit-on", "https://idp-jit.example.test", "jit.example.test", samlTenant1ID, SAMLConnectionSettings{
		EmailLinking: "verified_existing_user_only", JITProvisioning: true,
	})
	disabledID, disabledSettings := f.addConnection(t, "saml-link-disabled", "https://idp-disabled.example.test", "disabled.example.test", samlTenant1ID, SAMLConnectionSettings{
		EmailLinking: "disabled", JITProvisioning: false,
	})
	crossID, crossSettings := f.addConnection(t, "saml-cross-tenant", "https://idp-tenantb.example.test", "tenant-b.example.test", samlTenant2ID, SAMLConnectionSettings{
		EmailLinking: "verified_existing_user_only", JITProvisioning: false,
	})
	_ = jitOffID
	_ = disabledID

	// JIT disabled: unknown verified email fails closed and creates no link.
	start := f.startLogin(t, jitOffID, "jitoff.example.test")
	raw := f.responseXMLForStart(t, jitOffID, jitOffSettings, start, func(c *samlFixtureConfig) {
		c.Subject = "subject-jit-off"
		c.Email = "unknown@jitoff.example.test"
	})
	if _, err := f.callback(t, start.RelayState, raw); FederationErrorCode(err) != "federation.account_not_linked" {
		t.Fatalf("jit disabled err = %v", err)
	}

	// JIT enabled: provision exactly one realm account + memberships, then converge.
	jitStart := f.startLogin(t, jitOnID, "jit.example.test")
	jitRaw := f.responseXMLForStart(t, jitOnID, jitOnSettings, jitStart, func(c *samlFixtureConfig) {
		c.Subject = "subject-jit-on"
		c.Email = "newuser@jit.example.test"
		c.DisplayName = "New SAML User"
	})
	jitResult, err := f.callback(t, jitStart.RelayState, jitRaw)
	if err != nil {
		t.Fatalf("jit callback: %v", err)
	}
	if !jitResult.JITProvisioned || jitResult.Linked || jitResult.AccountID == "" ||
		jitResult.AccountID == samlAccount1ID || jitResult.Pair.SessionToken == "" {
		t.Fatalf("jit result = %+v", jitResult)
	}
	var accountStatus, identifierStatus string
	var tenantMembershipCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT a.status, ai.status,
		(SELECT COUNT(*) FROM auth.tenant_memberships tm WHERE tm.tenant_id = $3::uuid AND tm.account_id = a.id AND tm.status = 'active' AND tm.deleted_at IS NULL)
		FROM auth.accounts a JOIN auth.account_identifiers ai ON ai.account_id = a.id AND ai.realm_id = a.realm_id
		WHERE a.id = $1::uuid AND ai.realm_id = $2::uuid AND ai.identifier_type = 'email' AND ai.status = 'verified'`,
		jitResult.AccountID, samlRealmID, samlTenant1ID).Scan(&accountStatus, &identifierStatus, &tenantMembershipCount); err != nil {
		t.Fatalf("inspect jit account: %v", err)
	}
	if accountStatus != "active" || identifierStatus != "verified" || tenantMembershipCount != 1 {
		t.Fatalf("jit account status=%s identifier=%s memberships=%d", accountStatus, identifierStatus, tenantMembershipCount)
	}
	repeatStart := f.startLogin(t, "saml-jit-on", "jit.example.test")
	repeatRaw := f.responseXMLForStart(t, jitOnID, jitOnSettings, repeatStart, func(c *samlFixtureConfig) {
		c.Subject = "subject-jit-on"
		c.Email = "newuser@jit.example.test"
	})
	repeatResult, err := f.callback(t, repeatStart.RelayState, repeatRaw)
	if err != nil {
		t.Fatalf("repeat jit callback: %v", err)
	}
	if repeatResult.AccountID != jitResult.AccountID || repeatResult.JITProvisioned {
		t.Fatalf("repeat result = %+v", repeatResult)
	}

	// email_linking=disabled denies linking an existing verified email.
	disabledStart := f.startLogin(t, disabledID, "disabled.example.test")
	disabledRaw := f.responseXMLForStart(t, disabledID, disabledSettings, disabledStart, func(c *samlFixtureConfig) {
		c.Subject = "subject-disabled-link"
		c.Email = "link@disabled.example.test"
	})
	if _, err := f.callback(t, disabledStart.RelayState, disabledRaw); FederationErrorCode(err) != "federation.account_not_linked" {
		t.Fatalf("email linking disabled err = %v", err)
	}

	// Cross-tenant link denied: verified email account belongs to realm but has
	// no membership in connection tenant2; no federated identity row is created.
	crossStart := f.startLogin(t, crossID, "tenant-b.example.test")
	crossRaw := f.responseXMLForStart(t, crossID, crossSettings, crossStart, func(c *samlFixtureConfig) {
		c.Subject = "subject-cross"
		c.Email = "cross@tenant-b.example.test"
	})
	if _, err := f.callback(t, crossStart.RelayState, crossRaw); FederationErrorCode(err) != "federation.membership_required" {
		t.Fatalf("cross tenant err = %v", err)
	}
	fedRepo := store.NewFederatedIdentityRepository(f.st)
	crossHash, err := HashFederationSubject(f.secret, crossID, "subject-cross")
	if err != nil {
		t.Fatal(err)
	}
	if rec, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, samlRealmID, crossID, crossHash, false); err != nil || rec != nil {
		t.Fatalf("cross tenant link should not exist: %+v err=%v", rec, err)
	}
}

func TestSAMLFlowECSignerRequestSigningAndCertRotation(t *testing.T) {
	f := newSAMLFlowFixture(t)
	ecSigner := newSAMLTestSigner(t, "ec", "ecdsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	expiredSigner := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-3*time.Hour), samlTestNow.Add(-2*time.Hour))
	spSigner := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	settings := SAMLConnectionSettings{
		CertificatePEM:          "",
		CertificatesPEM:         []string{expiredSigner.certPEM, ecSigner.certPEM},
		EmailLinking:            "verified_existing_user_only",
		SPPrivateKeyPEM:         samlTestPrivateKeyPEM(t, spSigner),
		RequestSigningAlgorithm: "rsa-sha256",
	}
	f.signer = ecSigner
	connID, effective := f.addConnection(t, "saml-ec-signed", "https://idp-ec.example.test", "link.example.test", samlTenant1ID, settings)

	// StartLogin includes SP redirect signature parameters verifiable with the SP public key.
	start := f.startLogin(t, connID, "link.example.test")
	parsed, err := url.Parse(start.AuthorizationURL)
	if err != nil {
		t.Fatal(err)
	}
	rawQuery := parsed.RawQuery
	sigIndex := strings.Index(rawQuery, "&Signature=")
	if sigIndex <= 0 {
		t.Fatalf("signed redirect query missing Signature: %s", start.AuthorizationURL)
	}
	signedPart := rawQuery[:sigIndex]
	rest := rawQuery[sigIndex+len("&Signature="):]
	if amp := strings.Index(rest, "&"); amp >= 0 {
		rest = rest[:amp]
	}
	sigValue, err := url.QueryUnescape(rest)
	if err != nil {
		t.Fatal(err)
	}
	sigBytes, err := base64.StdEncoding.DecodeString(sigValue)
	if err != nil {
		t.Fatalf("decode redirect signature: %v", err)
	}
	if !strings.Contains(signedPart, "SigAlg=") || !strings.Contains(signedPart, "SAMLRequest=") || !strings.Contains(signedPart, "RelayState=") {
		t.Fatalf("signed redirect query incomplete: %s", signedPart)
	}
	digest, err := digestSAMLBytes(crypto.SHA256, []byte(signedPart))
	if err != nil {
		t.Fatal(err)
	}
	pub := spSigner.key.Public().(*rsa.PublicKey)
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest, sigBytes); err != nil {
		t.Fatalf("verify redirect signature: %v", err)
	}

	// EC-signed assertion with rotation cert list (expired first) succeeds.
	raw := f.responseXMLForStart(t, connID, effective, start, func(c *samlFixtureConfig) {
		c.Signer = ecSigner
		c.Email = "link@link.example.test"
	})
	result, err := f.callback(t, start.RelayState, raw)
	if err != nil {
		t.Fatalf("EC callback: %v", err)
	}
	if result.AccountID != samlAccount1ID || !result.Linked {
		t.Fatalf("EC result = %+v", result)
	}
}

func TestSAMLFlowProviderConnectionCompatibilityPath(t *testing.T) {
	f := newSAMLFlowFixture(t)
	actor := f.actor(samlTenant1ID)
	configMap := map[string]any{
		"idp_entity_id":   "https://idp-provider.example.test",
		"sso_url":         "https://idp-provider.example.test/sso",
		"certificate_pem": f.signer.certPEM,
		"sp_entity_id":    samlSPEntityID,
		"acs_url":         samlACSURL,
	}
	rawConfig, err := json.Marshal(configMap)
	if err != nil {
		t.Fatal(err)
	}
	created, err := f.providerSvc.CreateProviderConnection(f.ctx, actor, ProviderConnectionCreateRequest{
		Name: "SAML Provider Conn", Strategy: "saml", Configuration: rawConfig,
	})
	if err != nil {
		t.Fatalf("create SAML provider connection: %v", err)
	}
	dom, err := f.providerSvc.AddProviderConnectionDomain(f.ctx, actor, created.ID, "provider.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.providerSvc.VerifyProviderConnectionDomain(f.ctx, actor, created.ID, dom.ID, dom.VerificationToken); err != nil {
		t.Fatal(err)
	}
	settings, err := SAMLConnectionSettingsFromProviderConfig(SAMLProviderConfig{
		IdPEntityID: "https://idp-provider.example.test", SSOURL: "https://idp-provider.example.test/sso",
		CertificatePEM: f.signer.certPEM, SPEntityID: samlSPEntityID, ACSURL: samlACSURL,
	})
	if err != nil {
		t.Fatal(err)
	}
	start := f.startLogin(t, created.ID, "provider.example.test")
	cfg := samlFixtureConfig{
		InResponseTo: start.RequestID, SCDInResponseTo: start.RequestID,
		SignAssertion: true, Signer: f.signer, IssueInstant: f.clock.now,
		Subject: "subject-provider", Email: "link@provider.example.test",
		ResponseID: "_resp-provider", AssertionID: "_assert-provider",
	}
	rawXML := buildSAMLSignedFixture(t, cfg, settings, f.clock.now)
	result, err := f.callback(t, start.RelayState, rawXML)
	if err != nil {
		t.Fatalf("provider SAML callback: %v", err)
	}
	if result.AccountID != samlAccount1ID || !result.Linked || result.ConnectionKind != "provider" {
		t.Fatalf("provider result = %+v", result)
	}
}
