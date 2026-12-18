package ceremony_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

func ldapTestAuthParams(connectionRef, domain, identity, password string) ceremony.LDAPDirectoryAuthParams {
	return ceremony.LDAPDirectoryAuthParams{
		ConnectionID: connectionRef,
		Domain:       domain,
		ClientID:     fedClient,
		RedirectURI:  "https://app.example.test/callback",
		Identity:     identity,
		Password:     password,
	}
}

func TestLDAPDirectoryAuthSuccessLinkRepeatAndSession(t *testing.T) {
	f := seedFederationFixture(t)
	allowedGroup := "cn=engineering,ou=groups,dc=example,dc=test"
	response := ldapTestGatewayResponseBody(t,
		"alice@example.test", "ldap-subject-alice", "uid=alice,ou=people,dc=example,dc=test",
		"link@example.test", true, "Alice Example",
		[]string{allowedGroup, "cn=platform-admins,ou=groups,dc=example,dc=test"}, "active")
	g := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) {
		return http.StatusOK, response
	})
	client := ldapTestNewGatewayClient(t, g.URL(), 2*time.Second, nil)
	actor := f.identityActor()
	conn := ldapTestCreateConnection(t, f, actor, "ldap-success", "https://ldap-success.example.test", "example.test", "", fedClient)
	cfg := ldapTestConnectionConfig(conn.ID)
	resolver := func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		return cfg, nil
	}
	svc := ldapTestNewAuthService(t, f, client, resolver, []string{conn.ID}, []string{fedApp}, 2*time.Second)

	params := ldapTestAuthParams(conn.ID, "Example.Test.", "Alice@Example.Test", "correct-P@ssw0rd")
	result, err := svc.Authenticate(f.ctx, params)
	if err != nil {
		t.Fatalf("directory authenticate: %v", err)
	}
	if result.AccountID != fedAccount || result.Linked != true || result.JITProvisioned ||
		result.ConnectionID != conn.ID || result.ConnectionKind != "identity" ||
		result.TenantID != fedTenant || result.ApplicationID != fedApp ||
		result.RealmID != fedRealm || result.ClientID != fedClient ||
		result.ContextType != "tenant" || result.AssuranceLevel != "aal1" ||
		result.Pair.SessionToken == "" || result.Pair.RefreshToken == "" {
		t.Fatalf("result = %+v", result)
	}
	if len(result.AuthMethods) != 2 || result.AuthMethods[0] != "federation" || result.AuthMethods[1] != "ldap" {
		t.Fatalf("auth methods = %v", result.AuthMethods)
	}
	if g.Calls() != 1 {
		t.Fatalf("gateway calls = %d", g.Calls())
	}
	last := g.LastRequest()
	if last.ConnectionID != conn.ID || last.Profile != "ldap" ||
		last.BindIdentity != "alice@example.test" || last.Password != "correct-P@ssw0rd" ||
		last.SearchBase != cfg.SearchBase || last.FilterKey != cfg.FilterKey ||
		last.StableIdentifier != cfg.StableIdentifier || len(last.Attributes) != len(cfg.Attributes) {
		t.Fatalf("gateway request = %+v", last)
	}
	if g.LastAuthHeader() != "" {
		t.Fatalf("unexpected auth header %q", g.LastAuthHeader())
	}

	// Issued session validates through the existing ceremony validator.
	tx, err := f.pool.Begin(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := ceremony.ValidateSessionToken(f.ctx, f.st, tx, ceremony.Config{TokenSecret: f.secret}, result.Pair.SessionToken, f.now.Add(time.Minute))
	_ = tx.Rollback(f.ctx)
	if err != nil {
		t.Fatalf("validate issued session: %v", err)
	}
	if sess.AccountID != fedAccount || sess.TenantID != fedTenant ||
		sess.RealmID != fedRealm || sess.ApplicationID != fedApp || sess.ClientID != fedClient {
		t.Fatalf("session = %+v", sess)
	}

	fedRepo := store.NewFederatedIdentityRepository(f.st)
	subjectHash, err := ceremony.HashFederationSubject(f.secret, conn.ID, "ldap-subject-alice")
	if err != nil {
		t.Fatal(err)
	}
	link, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn.ID, subjectHash, false)
	if err != nil || link == nil || link.AccountID != fedAccount || link.Status != "active" {
		t.Fatalf("federated identity link = %+v err=%v", link, err)
	}

	// Repeat login by connection key converges on the same link/account.
	repeatParams := ldapTestAuthParams(conn.ConnectionKey, "example.test", "alice@example.test", "correct-P@ssw0rd")
	repeat, err := svc.Authenticate(f.ctx, repeatParams)
	if err != nil {
		t.Fatalf("repeat directory authenticate: %v", err)
	}
	if repeat.AccountID != fedAccount || repeat.Linked || repeat.JITProvisioned || repeat.FederatedIdentityID != link.ID {
		t.Fatalf("repeat result = %+v", repeat)
	}
	if g.Calls() != 2 {
		t.Fatalf("gateway calls after repeat = %d", g.Calls())
	}
	var linkCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM auth.federated_identities
		WHERE connection_id = $1::uuid AND deleted_at IS NULL`, conn.ID).Scan(&linkCount); err != nil {
		t.Fatal(err)
	}
	if linkCount != 1 {
		t.Fatalf("federated identity count = %d", linkCount)
	}
}

func TestLDAPDirectoryAuthJITAndEmailLinkingPolicy(t *testing.T) {
	f := seedFederationFixture(t)
	g := newLDAPTestGateway(t, nil)
	client := ldapTestNewGatewayClient(t, g.URL(), 2*time.Second, nil)
	actor := f.identityActor()
	conn := ldapTestCreateConnection(t, f, actor, "ldap-policy", "https://ldap-policy.example.test", "example.test", "", fedClient)
	var mu sync.Mutex
	cfg := ldapTestConnectionConfig(conn.ID)
	setPolicy := func(emailLinking string, jit bool) {
		mu.Lock()
		defer mu.Unlock()
		cfg.EmailLinking = emailLinking
		cfg.JITProvisioning = jit
	}
	getConfig := func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		mu.Lock()
		defer mu.Unlock()
		return cfg, nil
	}
	svc := ldapTestNewAuthService(t, f, client, getConfig, []string{conn.ID}, []string{fedApp}, 2*time.Second)
	fedRepo := store.NewFederatedIdentityRepository(f.st)
	password := "policy-P@ssw0rd"
	allowedGroup := "cn=engineering,ou=groups,dc=example,dc=test"

	// JIT disabled denies an unknown verified email and creates no link.
	setPolicy("verified_existing_user_only", false)
	newUserResponse := ldapTestGatewayResponseBody(t,
		"newuser@example.test", "ldap-subject-newuser", "uid=newuser,ou=people,dc=example,dc=test",
		"newuser@example.test", true, "New User", []string{allowedGroup}, "active")
	g.SetResponse(http.StatusOK, newUserResponse)
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "newuser@example.test", password)); ceremony.FederationErrorCode(err) != "federation.account_not_linked" {
		t.Fatalf("jit disabled err = %v", err)
	}
	newSubjectHash, err := ceremony.HashFederationSubject(f.secret, conn.ID, "ldap-subject-newuser")
	if err != nil {
		t.Fatal(err)
	}
	if rec, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn.ID, newSubjectHash, false); err != nil || rec != nil {
		t.Fatalf("jit disabled created link: %+v err=%v", rec, err)
	}
	if count := ldapTestEmailIdentifierCount(t, f, "newuser@example.test"); count != 0 {
		t.Fatalf("jit disabled created identifiers = %d", count)
	}

	// JIT enabled provisions exactly one realm account + verified email + memberships.
	setPolicy("verified_existing_user_only", true)
	jitResult, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "newuser@example.test", password))
	if err != nil {
		t.Fatalf("jit authenticate: %v", err)
	}
	if !jitResult.JITProvisioned || jitResult.Linked || jitResult.AccountID == "" ||
		jitResult.AccountID == fedAccount || jitResult.Pair.SessionToken == "" ||
		jitResult.ContextType != "tenant" || jitResult.TenantID != fedTenant {
		t.Fatalf("jit result = %+v", jitResult)
	}
	var accountStatus, identifierStatus string
	var tenantMemberCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT a.status, ai.status,
		(SELECT COUNT(*) FROM auth.tenant_memberships tm WHERE tm.tenant_id = $3::uuid AND tm.account_id = a.id AND tm.status = 'active' AND tm.deleted_at IS NULL)
		FROM auth.accounts a JOIN auth.account_identifiers ai ON ai.account_id = a.id
		WHERE a.id = $1::uuid AND ai.realm_id = $2::uuid AND ai.identifier_type = 'email' AND ai.status = 'verified'`,
		jitResult.AccountID, fedRealm, fedTenant).Scan(&accountStatus, &identifierStatus, &tenantMemberCount); err != nil {
		t.Fatalf("inspect jit account: %v", err)
	}
	if accountStatus != "active" || identifierStatus != "verified" || tenantMemberCount != 1 {
		t.Fatalf("jit account status=%s identifier=%s tenantMembers=%d", accountStatus, identifierStatus, tenantMemberCount)
	}
	repeat, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "newuser@example.test", password))
	if err != nil {
		t.Fatalf("jit repeat: %v", err)
	}
	if repeat.AccountID != jitResult.AccountID || repeat.JITProvisioned || repeat.Linked {
		t.Fatalf("jit repeat result = %+v", repeat)
	}
	if count := ldapTestEmailIdentifierCount(t, f, "newuser@example.test"); count != 1 {
		t.Fatalf("jit email identifiers = %d", count)
	}

	// email_linking=disabled denies linking an existing verified realm email.
	setPolicy("disabled", false)
	disabledLinkResponse := ldapTestGatewayResponseBody(t,
		"disabledlink@example.test", "ldap-subject-disabled-link", "uid=disabledlink,ou=people,dc=example,dc=test",
		"link@example.test", true, "Existing Link", nil, "active")
	g.SetResponse(http.StatusOK, disabledLinkResponse)
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "disabledlink@example.test", password)); ceremony.FederationErrorCode(err) != "federation.account_not_linked" {
		t.Fatalf("email linking disabled err = %v", err)
	}
	disabledSubjectHash, err := ceremony.HashFederationSubject(f.secret, conn.ID, "ldap-subject-disabled-link")
	if err != nil {
		t.Fatal(err)
	}
	if rec, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn.ID, disabledSubjectHash, false); err != nil || rec != nil {
		t.Fatalf("disabled email linking created link: %+v err=%v", rec, err)
	}

	// Unverified directory email blocks linkage even for an existing account.
	setPolicy("verified_existing_user_only", false)
	unverifiedResponse := ldapTestGatewayResponseBody(t,
		"unverified@example.test", "ldap-subject-unverified", "uid=unverified,ou=people,dc=example,dc=test",
		"link@example.test", false, "Unverified", nil, "active")
	g.SetResponse(http.StatusOK, unverifiedResponse)
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "unverified@example.test", password)); ceremony.FederationErrorCode(err) != "federation.email_unverified" {
		t.Fatalf("unverified email err = %v", err)
	}
	unverifiedSubjectHash, err := ceremony.HashFederationSubject(f.secret, conn.ID, "ldap-subject-unverified")
	if err != nil {
		t.Fatal(err)
	}
	if rec, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn.ID, unverifiedSubjectHash, false); err != nil || rec != nil {
		t.Fatalf("unverified email created link: %+v err=%v", rec, err)
	}

	// Verified email whose domain does not match the connection domain is rejected.
	mismatchResponse := ldapTestGatewayResponseBody(t,
		"mismatch@example.test", "ldap-subject-mismatch", "uid=mismatch,ou=people,dc=example,dc=test",
		"other@elsewhere.test", true, "Mismatch", nil, "active")
	g.SetResponse(http.StatusOK, mismatchResponse)
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "mismatch@example.test", password)); ceremony.FederationErrorCode(err) != "federation.email_domain_mismatch" {
		t.Fatalf("email domain mismatch err = %v", err)
	}
	mismatchSubjectHash, err := ceremony.HashFederationSubject(f.secret, conn.ID, "ldap-subject-mismatch")
	if err != nil {
		t.Fatal(err)
	}
	if rec, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn.ID, mismatchSubjectHash, false); err != nil || rec != nil {
		t.Fatalf("mismatched email created link: %+v err=%v", rec, err)
	}

	// Denied attempts must not issue sessions.
	var sessionCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM auth.sessions WHERE account_id = $1::uuid`, fedAccount).Scan(&sessionCount); err != nil {
		t.Fatal(err)
	}
	// Only the JIT account should have sessions, not the existing account.
	if sessionCount != 0 {
		t.Fatalf("denied directory attempts issued %d sessions for existing account", sessionCount)
	}
}

func ldapTestEmailIdentifierCount(t *testing.T, f *federationFixture, email string) int {
	t.Helper()
	var count int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM auth.account_identifiers
		WHERE realm_id = $1::uuid AND identifier_type = 'email' AND normalized_hash = $2 AND deleted_at IS NULL`,
		fedRealm, ceremony.HashAccountIdentifier(f.secret, email)).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestLDAPDirectoryAuthStatusContractAndTimeoutFailures(t *testing.T) {
	f := seedFederationFixture(t)
	g := newLDAPTestGateway(t, nil)
	client := ldapTestNewGatewayClient(t, g.URL(), 2*time.Second, nil)
	actor := f.identityActor()
	conn := ldapTestCreateConnection(t, f, actor, "ldap-statuses", "https://ldap-statuses.example.test", "example.test", "", fedClient)
	cfg := ldapTestConnectionConfig(conn.ID)
	resolver := func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		return cfg, nil
	}
	svc := ldapTestNewAuthService(t, f, client, resolver, []string{conn.ID}, []string{fedApp}, 2*time.Second)
	fedRepo := store.NewFederatedIdentityRepository(f.st)
	password := "status-P@ssw0rd-do-not-leak"

	valid := ldapTestGatewayResponseBody(t,
		"alice@example.test", "ldap-subject-status", "uid=alice,ou=people,dc=example,dc=test",
		"link@example.test", true, "Alice", nil, "active")
	duplicate := strings.Replace(valid, `"account_status":"active"`, `"account_status":"active","account_status":"active"`, 1)
	cases := []struct {
		name   string
		status int
		body   string
		code   string
	}{
		{"wrong password", http.StatusUnauthorized, `{"provider-body-secret":"do-not-leak"}`, "federation.directory_credentials_invalid"},
		{"disabled http", http.StatusForbidden, `{"provider-body-secret":"do-not-leak"}`, "federation.directory_account_disabled"},
		{"unknown identity http", http.StatusNotFound, `{"provider-body-secret":"do-not-leak"}`, "federation.directory_identity_not_found"},
		{"locked http", http.StatusLocked, `{"provider-body-secret":"do-not-leak"}`, "federation.directory_account_locked"},
		{"bad request http", http.StatusBadRequest, `{"provider-body-secret":"do-not-leak"}`, "federation.provider_contract"},
		{"server error http", http.StatusInternalServerError, `{"provider-body-secret":"do-not-leak"}`, "federation.provider_unavailable"},
		{"rate limited http", http.StatusTooManyRequests, `{"provider-body-secret":"do-not-leak"}`, "federation.rate_limited"},
		{"redirect http", http.StatusFound, `{"provider-body-secret":"do-not-leak"}`, "federation.provider_contract"},
		{"disabled status body", http.StatusOK, ldapTestGatewayResponseBody(t, "alice@example.test", "ldap-subject-status", "uid=alice", "link@example.test", true, "Alice", nil, "disabled"), "federation.directory_account_disabled"},
		{"locked status body", http.StatusOK, ldapTestGatewayResponseBody(t, "alice@example.test", "ldap-subject-status", "uid=alice", "link@example.test", true, "Alice", nil, "locked"), "federation.directory_account_locked"},
		{"unknown status body", http.StatusOK, ldapTestGatewayResponseBody(t, "alice@example.test", "ldap-subject-status", "uid=alice", "link@example.test", true, "Alice", nil, "unknown"), "federation.directory_identity_not_found"},
		{"invalid status body", http.StatusOK, ldapTestGatewayResponseBody(t, "alice@example.test", "ldap-subject-status", "uid=alice", "link@example.test", true, "Alice", nil, "weird"), "federation.provider_contract"},
		{"mismatched response identity", http.StatusOK, ldapTestGatewayResponseBody(t, "bob@example.test", "ldap-subject-status", "uid=alice", "link@example.test", true, "Alice", nil, "active"), "federation.subject_mismatch"},
		{"unknown field", http.StatusOK, strings.TrimSuffix(valid, "}") + `,"unexpected":"provider-body-secret-do-not-leak"}`, "federation.provider_contract"},
		{"duplicate field", http.StatusOK, duplicate, "federation.provider_contract"},
		{"trailing json", http.StatusOK, valid + ` {}`, "federation.provider_contract"},
		{"missing email_verified", http.StatusOK, `{"bind_identity":"alice@example.test","subject":"s","dn":"uid=alice","email":"link@example.test","account_status":"active"}`, "federation.provider_contract"},
		{"oversized groups", http.StatusOK, ldapTestGatewayResponseBody(t, "alice@example.test", "ldap-subject-status", "uid=alice", "link@example.test", true, "Alice", make([]string, 65), "active"), "federation.provider_contract"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g.SetResponse(tc.status, tc.body)
			result, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "alice@example.test", password))
			if result != nil {
				t.Fatalf("failed case returned result = %+v", result)
			}
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			errText := err.Error()
			for _, sensitive := range []string{
				password, "provider-body-secret", "do-not-leak", "link@example.test",
			} {
				if strings.Contains(errText, sensitive) {
					t.Fatalf("error leaked sensitive value %q: %v", sensitive, err)
				}
			}
		})
	}
	subjectHash, err := ceremony.HashFederationSubject(f.secret, conn.ID, "ldap-subject-status")
	if err != nil {
		t.Fatal(err)
	}
	if link, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn.ID, subjectHash, false); err != nil || link != nil {
		t.Fatalf("failed attempts created link: %+v err=%v", link, err)
	}

	// Adapter timeout is bounded and typed.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(valid))
	}))
	defer slow.Close()
	slowClient := ldapTestNewGatewayClient(t, slow.URL, 2*time.Second, nil)
	slowSvc := ldapTestNewAuthService(t, f, slowClient, resolver, []string{conn.ID}, []string{fedApp}, 30*time.Millisecond)
	start := time.Now()
	if _, err := slowSvc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "alice@example.test", password)); ceremony.FederationErrorCode(err) != "federation.provider_timeout" {
		t.Fatalf("service timeout err = %v", err)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("service timeout was not bounded: %v", elapsed)
	}
}

func TestLDAPDirectoryAuthCrossTenantRealmClientAndRedirectDenial(t *testing.T) {
	f := seedFederationFixture(t)
	g := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) {
		switch req.BindIdentity {
		case "cross@tenant-b.test":
			return http.StatusOK, ldapTestGatewayResponseBody(t,
				"cross@tenant-b.test", "ldap-subject-cross", "uid=cross,ou=people,dc=tenant-b,dc=test",
				"cross@tenant-b.test", true, "Cross User", nil, "active")
		default:
			return http.StatusOK, ldapTestGatewayResponseBody(t,
				"alice@example.test", "ldap-subject-alice-tenant", "uid=alice,ou=people,dc=example,dc=test",
				"link@example.test", true, "Alice", nil, "active")
		}
	})
	client := ldapTestNewGatewayClient(t, g.URL(), 2*time.Second, nil)
	actorA := f.identityActor()
	actorB := f.identityActor()
	actorB.TenantID = fedTenant2
	connA := ldapTestCreateConnection(t, f, actorA, "ldap-tenant-a", "https://ldap-tenant-a.example.test", "example.test", "", fedClient)
	connB := ldapTestCreateConnection(t, f, actorB, "ldap-tenant-b", "https://ldap-tenant-b.example.test", "tenant-b.test", "", fedClient)

	// Seed a second realm/application/tenant/client to exercise cross-realm denial.
	const (
		ldapRealmB  = "0198f1a4-7c0e-7c22-8c22-8c228c228c22"
		ldapAppB    = "0198f1a4-7c0e-7b22-8b22-8b228b228b22"
		ldapTenantB = "0198f1a4-7c0e-7a22-8a22-8a228a228a22"
		ldapClientB = "0198f1a4-7c0e-7e22-8e22-8e228e228e22"
	)
	if _, err := f.pool.Exec(f.ctx, `INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, 'us', 'https://auth-b.example.test', 'LDAP Realm B', 'auth-b.example.test', 'Auth B', 'ldap-realm-b', 'active', $1::uuid, $1::uuid, $2, $2)`, ldapRealmB, f.now); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(f.ctx, `INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, 'LDAP App B', $2::uuid, 'ldap-app-b', 'active', $1::uuid, $1::uuid, $3, $3)`, ldapAppB, ldapRealmB, f.now); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(f.ctx, `INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
		VALUES ($1::uuid, 'LDAP Tenant B', 'ldap-tenant-b', true, $2::uuid, $3, $3)`, ldapTenantB, ldapAppB, f.now); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(f.ctx, `INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, 'LDAP Client B', '', 'https://b.example.test/callback', 'authorization_code', 'openid', false, false, true, true, 'active', 300, $3, $3)`, ldapClientB, ldapAppB, f.now); err != nil {
		t.Fatal(err)
	}
	actorRealmB := ceremony.FederationActor{TenantID: ldapTenantB, ApplicationID: ldapAppB, RealmID: ldapRealmB, Subject: fedSubject}
	connRealmB := ldapTestCreateConnection(t, f, actorRealmB, "ldap-realm-b", "https://ldap-realm-b.example.test", "realm-b.test", "", ldapClientB)

	// Pending (unverified) domain connection.
	icSvc, err := ceremony.NewIdentityConnectionService(f.st, ceremony.Config{TokenSecret: f.secret})
	if err != nil {
		t.Fatal(err)
	}
	connPending, err := icSvc.CreateIdentityConnection(f.ctx, actorA, ceremony.IdentityConnectionCreateRequest{
		ConnectionKey: "ldap-pending", Protocol: "ldap", Issuer: "https://ldap-pending.example.test",
		ClientID: fedClient, Status: "active",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := icSvc.AddIdentityConnectionDomain(f.ctx, actorA, connPending.ID, "pending.example.test"); err != nil {
		t.Fatal(err)
	}
	_ = connRealmB

	allowedConnections := []string{connA.ID, connB.ID, connPending.ID}
	resolver := func(_ context.Context, row *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		return ldapTestConnectionConfig(row.ID), nil
	}
	svc := ldapTestNewAuthService(t, f, client, resolver, allowedConnections, []string{fedApp}, 2*time.Second)
	fedRepo := store.NewFederatedIdentityRepository(f.st)
	password := "denial-P@ssw0rd"

	// Cross-tenant verified email account lacks membership in connection tenant.
	callsBefore := g.Calls()
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(connB.ID, "tenant-b.test", "cross@tenant-b.test", password)); ceremony.FederationErrorCode(err) != "federation.membership_required" {
		t.Fatalf("cross-tenant err = %v", err)
	}
	if g.Calls() != callsBefore+1 {
		t.Fatalf("cross-tenant adapter calls = %d", g.Calls())
	}
	crossHash, err := ceremony.HashFederationSubject(f.secret, connB.ID, "ldap-subject-cross")
	if err != nil {
		t.Fatal(err)
	}
	if link, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, connB.ID, crossHash, false); err != nil || link != nil {
		t.Fatalf("cross-tenant created link: %+v err=%v", link, err)
	}

	// Domain not verified for the requested connection.
	callsBefore = g.Calls()
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(connA.ID, "tenant-b.test", "alice@example.test", password)); ceremony.FederationErrorCode(err) != "federation.domain_not_verified" {
		t.Fatalf("domain mismatch err = %v", err)
	}
	if g.Calls() != callsBefore {
		t.Fatalf("domain mismatch reached adapter")
	}

	// Pending/unverified domain fails closed before adapter call.
	callsBefore = g.Calls()
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(connPending.ID, "pending.example.test", "alice@example.test", password)); ceremony.FederationErrorCode(err) != "federation.domain_not_verified" {
		t.Fatalf("pending domain err = %v", err)
	}
	if g.Calls() != callsBefore {
		t.Fatalf("pending domain reached adapter")
	}

	// Cross-realm connection not in the runtime allowlist fails closed.
	callsBefore = g.Calls()
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(connRealmB.ID, "realm-b.test", "alice@example.test", password)); ceremony.FederationErrorCode(err) != "federation.connection_scope_denied" {
		t.Fatalf("cross-realm allowlist err = %v", err)
	}
	if g.Calls() != callsBefore {
		t.Fatalf("cross-realm connection reached adapter")
	}

	// Foreign client and disallowed redirect fail before adapter call.
	foreignClientParams := ldapTestAuthParams(connA.ID, "example.test", "alice@example.test", password)
	foreignClientParams.ClientID = fedClient2
	if _, err := svc.Authenticate(f.ctx, foreignClientParams); ceremony.FederationErrorCode(err) != "federation.client_invalid" {
		t.Fatalf("foreign client err = %v", err)
	}
	badRedirectParams := ldapTestAuthParams(connA.ID, "example.test", "alice@example.test", password)
	badRedirectParams.RedirectURI = "https://evil.example.test/callback"
	if _, err := svc.Authenticate(f.ctx, badRedirectParams); ceremony.FederationErrorCode(err) != "federation.redirect_not_allowed" {
		t.Fatalf("bad redirect err = %v", err)
	}
	if g.Calls() != callsBefore {
		t.Fatalf("client/redirect denial reached adapter: calls=%d want=%d", g.Calls(), callsBefore)
	}

	// Disabled/suspended connection fails closed.
	disabled, err := icSvc.DisableIdentityConnection(f.ctx, actorA, connA.ID)
	if err != nil || disabled.Status != "suspended" {
		t.Fatalf("disable connection: %+v err=%v", disabled, err)
	}
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(connA.ID, "example.test", "alice@example.test", password)); ceremony.FederationErrorCode(err) != "federation.connection_disabled" {
		t.Fatalf("disabled connection err = %v", err)
	}
}

func TestLDAPDirectoryAuthConfigSecretAndVersionRevalidationFailClosed(t *testing.T) {
	f := seedFederationFixture(t)
	actor := f.identityActor()
	conn := ldapTestCreateConnection(t, f, actor, "ldap-config", "https://ldap-config.example.test", "example.test", "", fedClient)
	const secretRef = "env:IROVEE_FEDERATION_SECRET_LDAP_BIND"
	secretConn := ldapTestCreateConnection(t, f, actor, "ldap-secret", "https://ldap-secret.example.test", "secret.example.test", secretRef, fedClient)

	// Constructor fail-closed configuration.
	gateway := newLDAPTestGateway(t, nil)
	client := ldapTestNewGatewayClient(t, gateway.URL(), 2*time.Second, nil)
	baseResolver := func(_ context.Context, row *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		return ldapTestConnectionConfig(row.ID), nil
	}
	if _, err := ceremony.NewLDAPDirectoryAuthService(f.st, ceremony.LDAPDirectoryAuthServiceOptions{}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("disabled auth service err = %v", err)
	}
	invalidOptionCases := []ceremony.LDAPDirectoryAuthServiceOptions{
		{Enabled: true, ConfigResolver: baseResolver, AllowedConnectionIDs: []string{conn.ID}, AllowedApplicationIDs: []string{fedApp}},
		{Enabled: true, Gateway: client, AllowedConnectionIDs: []string{conn.ID}, AllowedApplicationIDs: []string{fedApp}},
		{Enabled: true, Gateway: client, ConfigResolver: baseResolver, AllowedApplicationIDs: []string{fedApp}},
		{Enabled: true, Gateway: client, ConfigResolver: baseResolver, AllowedConnectionIDs: []string{conn.ID}},
		{Enabled: true, Gateway: client, ConfigResolver: baseResolver, AllowedConnectionIDs: []string{"not-a-uuid"}, AllowedApplicationIDs: []string{fedApp}},
		{Enabled: true, Gateway: client, ConfigResolver: baseResolver, AllowedConnectionIDs: []string{conn.ID}, AllowedApplicationIDs: []string{"not-a-uuid"}},
		{Enabled: true, Gateway: client, ConfigResolver: baseResolver, AllowedConnectionIDs: []string{conn.ID}, AllowedApplicationIDs: []string{fedApp}, Timeout: -time.Second},
		{Enabled: true, Gateway: client, ConfigResolver: baseResolver, AllowedConnectionIDs: []string{conn.ID}, AllowedApplicationIDs: []string{fedApp}, Timeout: ceremony.MaxFederationProviderTimeout + time.Second},
	}
	for i, opts := range invalidOptionCases {
		if _, err := ceremony.NewLDAPDirectoryAuthService(f.st, opts); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
			t.Fatalf("invalid options %d err = %v", i, err)
		}
	}

	// Invalid connection configuration fails closed before adapter call.
	configCases := []struct {
		name   string
		mutate func(*ceremony.LDAPDirectoryConnectionConfig)
		code   string
	}{
		{"invalid filter key", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.FilterKey = "(uid=*)" }, "federation.connection_invalid"},
		{"invalid search base", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.SearchBase = "ou=people)(uid=*" }, "federation.connection_invalid"},
		{"missing search base", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.SearchBase = "" }, "federation.connection_invalid"},
		{"invalid email linking", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.EmailLinking = "always" }, "federation.connection_invalid"},
		{"unknown attribute", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.Attributes = []string{"userPassword"} }, "federation.connection_invalid"},
		{"oversized group allowlist", func(c *ceremony.LDAPDirectoryConnectionConfig) {
			c.GroupAllowlist = make([]string, ceremony.LDAPDirectoryMaxGroupAllowlistItems+1)
		}, "federation.connection_invalid"},
		{"connection mismatch", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.ConnectionID = fedApp }, "federation.connection_scope_denied"},
	}
	for _, tc := range configCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := ldapTestConnectionConfig(conn.ID)
			tc.mutate(&cfg)
			resolver := func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
				return cfg, nil
			}
			svc := ldapTestNewAuthService(t, f, client, resolver, []string{conn.ID}, []string{fedApp}, 2*time.Second)
			_, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "alice@example.test", "config-P@ssw0rd"))
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			if gateway.Calls() != 0 {
				t.Fatalf("invalid config reached gateway %d times", gateway.Calls())
			}
		})
	}
	resolverErrorSvc := ldapTestNewAuthService(t, f, client, func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		return ceremony.LDAPDirectoryConnectionConfig{}, errors.New("resolver secret detail")
	}, []string{conn.ID}, []string{fedApp}, 2*time.Second)
	if _, err := resolverErrorSvc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "alice@example.test", "config-P@ssw0rd")); ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
		t.Fatalf("resolver error err = %v", err)
	}
	if gateway.Calls() != 0 {
		t.Fatalf("resolver error reached gateway %d times", gateway.Calls())
	}

	// Missing/unavailable gateway credential secret fails closed without I/O.
	resolverErrSvc := ldapTestNewAuthService(t, f, client, baseResolver, []string{secretConn.ID}, []string{fedApp}, 2*time.Second)
	if _, err := resolverErrSvc.Authenticate(f.ctx, ldapTestAuthParams(secretConn.ID, "secret.example.test", "alice@example.test", "secret-P@ssw0rd")); ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
		t.Fatalf("missing secret resolver err = %v", err)
	}
	if gateway.Calls() != 0 {
		t.Fatalf("missing secret resolver reached gateway %d times", gateway.Calls())
	}
	erroringResolver := func(context.Context, string) (string, error) { return "", errors.New("secret backend down") }
	secretClient, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
		Enabled: true, GatewayURL: gateway.URL(), Timeout: 2 * time.Second, SecretResolver: erroringResolver,
	})
	if err != nil {
		t.Fatal(err)
	}
	errorSvc := ldapTestNewAuthService(t, f, secretClient, baseResolver, []string{secretConn.ID}, []string{fedApp}, 2*time.Second)
	if _, err := errorSvc.Authenticate(f.ctx, ldapTestAuthParams(secretConn.ID, "secret.example.test", "alice@example.test", "secret-P@ssw0rd")); ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
		t.Fatalf("secret resolver error err = %v", err)
	}
	if gateway.Calls() != 0 {
		t.Fatalf("secret resolver error reached gateway %d times", gateway.Calls())
	}

	// Adapter is called outside the DB transaction; a config_version change
	// observed in the callback transaction denies login and creates no link.
	versionGateway := newLDAPTestGateway(t, nil)
	versionClient := ldapTestNewGatewayClient(t, versionGateway.URL(), 2*time.Second, nil)
	var updateErr error
	versionGateway.SetResponder(func(req ldapTestGatewayRequest) (int, string) {
		_, updateErr = f.pool.Exec(f.ctx, `UPDATE auth.identity_connections SET config_version = config_version + 1 WHERE id = $1::uuid`, conn.ID)
		return http.StatusOK, ldapTestGatewayResponseBody(t,
			req.BindIdentity, "ldap-subject-version", "uid=alice,ou=people,dc=example,dc=test",
			"link@example.test", true, "Alice", nil, "active")
	})
	versionSvc := ldapTestNewAuthService(t, f, versionClient, baseResolver, []string{conn.ID}, []string{fedApp}, 2*time.Second)
	if _, err := versionSvc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "alice@example.test", "version-P@ssw0rd")); ceremony.FederationErrorCode(err) != "federation.connection_scope_denied" {
		t.Fatalf("version revalidation err = %v", err)
	}
	if updateErr != nil {
		t.Fatalf("adapter-in-flight config update failed (adapter likely held DB transaction): %v", updateErr)
	}
	if versionGateway.Calls() != 1 {
		t.Fatalf("version gateway calls = %d", versionGateway.Calls())
	}
	fedRepo := store.NewFederatedIdentityRepository(f.st)
	versionHash, err := ceremony.HashFederationSubject(f.secret, conn.ID, "ldap-subject-version")
	if err != nil {
		t.Fatal(err)
	}
	if link, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn.ID, versionHash, false); err != nil || link != nil {
		t.Fatalf("version change created link: %+v err=%v", link, err)
	}
}
