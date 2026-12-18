package ceremony_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type federationMockIdP struct {
	t             *testing.T
	server        *httptest.Server
	mu            sync.Mutex
	nonce         string
	subject       string
	email         string
	emailVerified bool
	name          string
	tokenCalls    int
}

func newFederationMockIdP(t *testing.T) *federationMockIdP {
	t.Helper()
	idp := &federationMockIdP{
		t: t, subject: "subject-1", email: "link@example.test",
		emailVerified: true, name: "Federated User",
	}
	idTokenKey := fedIDTokenTestRSAKey(t, 2048)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/jwks":
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keys": []map[string]any{fedIDTokenTestRSAJWK("mock-idp-key", &idTokenKey.PublicKey)},
			})
		case "/.well-known/openid-configuration":
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":                 srv.URL,
				"authorization_endpoint": srv.URL + "/authorize",
				"token_endpoint":         srv.URL + "/token",
				"userinfo_endpoint":      srv.URL + "/userinfo",
				"jwks_uri":               srv.URL + "/jwks",
			})
		case "/token":
			if r.Method != http.MethodPost {
				http.NotFound(w, r)
				return
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("mock parse token form: %v", err)
				http.Error(w, "bad form", http.StatusBadRequest)
				return
			}
			if r.PostForm.Get("grant_type") != "authorization_code" ||
				r.PostForm.Get("code") == "" || r.PostForm.Get("client_id") == "" ||
				r.PostForm.Get("client_secret") == "" || r.PostForm.Get("redirect_uri") == "" ||
				r.PostForm.Get("code_verifier") == "" {
				http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
				return
			}
			idp.mu.Lock()
			idp.tokenCalls++
			nonce := idp.nonce
			subject := idp.subject
			email := idp.email
			emailVerified := idp.emailVerified
			idp.mu.Unlock()
			now := time.Now().UTC()
			idToken := fedIDTokenTestSignRSA(t, "mock-idp-key", map[string]any{
				"iss": srv.URL, "sub": subject, "aud": "provider-client",
				"exp": now.Add(5 * time.Minute).Unix(), "iat": now.Add(-time.Second).Unix(),
				"nonce": nonce, "email": email, "email_verified": emailVerified,
			}, idTokenKey)
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "provider-access-secret", "token_type": "Bearer",
				"expires_in": 300, "scope": "openid email profile", "id_token": idToken,
			})
		case "/userinfo":
			if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer provider-access-secret" {
				http.Error(w, `{"error":"invalid_token"}`, http.StatusUnauthorized)
				return
			}
			idp.mu.Lock()
			subject := idp.subject
			email := idp.email
			emailVerified := idp.emailVerified
			name := idp.name
			idp.mu.Unlock()
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub": subject, "email": email, "email_verified": emailVerified, "name": name,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	idp.server = srv
	t.Cleanup(srv.Close)
	return idp
}

func (i *federationMockIdP) setIdentity(subject, email string, verified bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.subject = subject
	i.email = email
	i.emailVerified = verified
}

func (i *federationMockIdP) setNonce(nonce string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.nonce = nonce
}

func (i *federationMockIdP) calls() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.tokenCalls
}

func federationProviderConfigMap(idp *federationMockIdP, emailLinking string, jit bool) map[string]any {
	return map[string]any{
		"metadata_url":     idp.server.URL + "/.well-known/openid-configuration",
		"issuer":           idp.server.URL,
		"client_id":        "provider-client",
		"client_secret":    "provider-client-secret",
		"scopes":           []string{"openid", "email", "profile"},
		"redirect_origins": []string{"https://app.example.test"},
		"email_linking":    emailLinking,
		"jit_provisioning": jit,
	}
}

func marshalFederationConfig(t *testing.T, cfg map[string]any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func createFederationProviderConnection(t *testing.T, f *federationFixture, svc *ceremony.ProviderConnectionService, actor ceremony.FederationActor, idp *federationMockIdP, name, domain, emailLinking string, jit bool) (*ceremony.ProviderConnectionView, *ceremony.ConnectionDomainView) {
	t.Helper()
	conn, err := svc.CreateProviderConnection(f.ctx, actor, ceremony.ProviderConnectionCreateRequest{
		Name: name, Strategy: "oidc", DisplayName: name,
		Configuration: marshalFederationConfig(t, federationProviderConfigMap(idp, emailLinking, jit)),
	})
	if err != nil {
		t.Fatalf("create provider connection %s: %v", name, err)
	}
	dom, err := svc.AddProviderConnectionDomain(f.ctx, actor, conn.ID, domain)
	if err != nil {
		t.Fatalf("add domain %s: %v", domain, err)
	}
	if _, err := svc.VerifyProviderConnectionDomain(f.ctx, actor, conn.ID, dom.ID, dom.VerificationToken); err != nil {
		t.Fatalf("verify domain %s: %v", domain, err)
	}
	return conn, dom
}

func updateFederationProviderConfig(t *testing.T, f *federationFixture, svc *ceremony.ProviderConnectionService, actor ceremony.FederationActor, current *ceremony.ProviderConnectionView, idp *federationMockIdP, emailLinking string, jit bool) *ceremony.ProviderConnectionView {
	t.Helper()
	updated, err := svc.UpdateProviderConnection(f.ctx, actor, current.ID, ceremony.ProviderConnectionUpdateRequest{
		Configuration:   marshalFederationConfig(t, federationProviderConfigMap(idp, emailLinking, jit)),
		ExpectedVersion: &current.Version,
	})
	if err != nil {
		t.Fatalf("update provider config: %v", err)
	}
	return updated
}

func startFederationForTest(t *testing.T, f *federationFixture, svc *ceremony.FederationService, idp *federationMockIdP, connectionID, domain, redirectURI, clientID string) *ceremony.FederationStartResult {
	t.Helper()
	start, err := svc.StartLogin(f.ctx, ceremony.FederationStartParams{
		ConnectionID: connectionID, Domain: domain,
		RedirectURI: redirectURI, ClientID: clientID,
	})
	if err != nil {
		t.Fatalf("start federation login: %v", err)
	}
	parsed, err := url.Parse(start.AuthorizationURL)
	if err != nil {
		t.Fatalf("parse authorization url: %v", err)
	}
	q := parsed.Query()
	if q.Get("response_type") != "code" || q.Get("state") != start.State ||
		q.Get("nonce") == "" || q.Get("code_challenge") == "" ||
		q.Get("code_challenge_method") != "S256" || q.Get("client_id") != "provider-client" ||
		q.Get("redirect_uri") != redirectURI || !strings.Contains(q.Get("scope"), "openid") {
		t.Fatalf("authorization url = %s", start.AuthorizationURL)
	}
	idp.setNonce(q.Get("nonce"))
	return start
}

func callbackFederationForTest(t *testing.T, f *federationFixture, svc *ceremony.FederationService, state, redirectURI string) (*ceremony.FederationCallbackResult, error) {
	t.Helper()
	return svc.Callback(f.ctx, ceremony.FederationCallbackParams{
		State: state, Code: "provider-code", RedirectURI: redirectURI,
	})
}

func TestFederationFlowSuccessReplayExpiredMismatchesAndAccountRules(t *testing.T) {
	f := seedFederationFixture(t)
	idp := newFederationMockIdP(t)
	providerSvc, err := ceremony.NewProviderConnectionService(f.st, ceremony.Config{TokenSecret: f.secret})
	if err != nil {
		t.Fatal(err)
	}
	providerClient, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{Timeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	fedSvc, err := ceremony.NewFederationService(f.st, ceremony.FederationServiceOptions{
		Config: ceremony.Config{TokenSecret: f.secret}, Provider: providerClient,
	})
	if err != nil {
		t.Fatal(err)
	}
	actor := f.providerActor()
	conn, _ := createFederationProviderConnection(t, f, providerSvc, actor, idp, "Enterprise OIDC", "Example.Test.", "verified_existing_user_only", false)
	redirectURI := "https://app.example.test/callback"

	// Redirect not allowed fails closed at start.
	if _, err := fedSvc.StartLogin(f.ctx, ceremony.FederationStartParams{
		ConnectionID: conn.ID, Domain: "example.test",
		RedirectURI: "https://evil.example.test/callback", ClientID: fedClient,
	}); federationErrorCode(err) != "federation.redirect_not_allowed" {
		t.Fatalf("evil redirect err = %v", err)
	}

	// Happy path: verified existing email + active tenant membership links
	// federated identity and issues a session through IssueSession.
	start := startFederationForTest(t, f, fedSvc, idp, conn.ID, "Example.Test.", redirectURI, fedClient)
	result, err := callbackFederationForTest(t, f, fedSvc, start.State, "")
	if err != nil {
		t.Fatalf("callback: %v", err)
	}
	if result.AccountID != fedAccount || !result.Linked || result.JITProvisioned ||
		result.ContextType != "tenant" || result.TenantID != fedTenant ||
		result.Pair.SessionToken == "" || result.Pair.RefreshToken == "" {
		t.Fatalf("callback result = %+v", result)
	}
	tx, err := f.pool.Begin(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := ceremony.ValidateSessionToken(f.ctx, f.st, tx, ceremony.Config{TokenSecret: f.secret}, result.Pair.SessionToken, f.now.Add(time.Minute))
	_ = tx.Rollback(f.ctx)
	if err != nil {
		t.Fatalf("validate issued session: %v", err)
	}
	if sess.AccountID != fedAccount || sess.TenantID != fedTenant {
		t.Fatalf("session = %+v", sess)
	}
	fedRepo := store.NewFederatedIdentityRepository(f.st)
	subjectHash, err := ceremony.HashFederationSubject(f.secret, conn.ID, "subject-1")
	if err != nil {
		t.Fatal(err)
	}
	link, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn.ID, subjectHash, false)
	if err != nil || link == nil || link.AccountID != fedAccount || link.Status != "active" {
		t.Fatalf("federated identity link = %+v err=%v", link, err)
	}

	// Replay of the consumed state is rejected and never mints a second
	// session; unknown state is rejected as invalid.
	if _, err := callbackFederationForTest(t, f, fedSvc, start.State, ""); federationErrorCode(err) != "federation.state_replayed" {
		t.Fatalf("replay err = %v", err)
	}
	if _, err := callbackFederationForTest(t, f, fedSvc, "not-a-real-state", ""); federationErrorCode(err) != "federation.state_invalid" {
		t.Fatalf("unknown state err = %v", err)
	}

	// Expired state is rejected.
	shortSvc, err := ceremony.NewFederationService(f.st, ceremony.FederationServiceOptions{
		Config: ceremony.Config{TokenSecret: f.secret}, Provider: providerClient,
		StateTTL: 2 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	expiredStart := startFederationForTest(t, f, shortSvc, idp, conn.ID, "example.test", redirectURI, fedClient)
	time.Sleep(15 * time.Millisecond)
	if _, err := callbackFederationForTest(t, f, shortSvc, expiredStart.State, ""); federationErrorCode(err) != "federation.state_expired" {
		t.Fatalf("expired state err = %v", err)
	}

	// Callback redirect mismatch rejected.
	redirectStart := startFederationForTest(t, f, fedSvc, idp, conn.ID, "example.test", redirectURI, fedClient)
	if _, err := callbackFederationForTest(t, f, fedSvc, redirectStart.State, "https://app.example.test/other"); federationErrorCode(err) != "federation.redirect_mismatch" {
		t.Fatalf("redirect mismatch err = %v", err)
	}

	// Nonce mismatch rejected.
	nonceStart := startFederationForTest(t, f, fedSvc, idp, conn.ID, "example.test", redirectURI, fedClient)
	idp.setNonce("wrong-nonce")
	if _, err := callbackFederationForTest(t, f, fedSvc, nonceStart.State, ""); federationErrorCode(err) != "federation.nonce_mismatch" {
		t.Fatalf("nonce mismatch err = %v", err)
	}

	// Unverified email and mismatched email domain fail closed.
	unverifiedStart := startFederationForTest(t, f, fedSvc, idp, conn.ID, "example.test", redirectURI, fedClient)
	idp.setIdentity("subject-unverified", "unverified@example.test", false)
	if _, err := callbackFederationForTest(t, f, fedSvc, unverifiedStart.State, ""); federationErrorCode(err) != "federation.email_unverified" {
		t.Fatalf("unverified email err = %v", err)
	}
	domainStart := startFederationForTest(t, f, fedSvc, idp, conn.ID, "example.test", redirectURI, fedClient)
	idp.setIdentity("subject-domain", "user@elsewhere.test", true)
	if _, err := callbackFederationForTest(t, f, fedSvc, domainStart.State, ""); federationErrorCode(err) != "federation.email_domain_mismatch" {
		t.Fatalf("email domain mismatch err = %v", err)
	}

	// email_linking=disabled denies linking an existing verified email.
	current := updateFederationProviderConfig(t, f, providerSvc, actor, conn, idp, "disabled", false)
	idp.setIdentity("subject-disabled-link", "link@example.test", true)
	disabledStart := startFederationForTest(t, f, fedSvc, idp, current.ID, "example.test", redirectURI, fedClient)
	if _, err := callbackFederationForTest(t, f, fedSvc, disabledStart.State, ""); federationErrorCode(err) != "federation.account_not_linked" {
		t.Fatalf("email linking disabled err = %v", err)
	}

	// JIT disabled denies unknown verified email.
	current = updateFederationProviderConfig(t, f, providerSvc, actor, current, idp, "verified_existing_user_only", false)
	idp.setIdentity("subject-new", "newuser@example.test", true)
	noJITStart := startFederationForTest(t, f, fedSvc, idp, current.ID, "example.test", redirectURI, fedClient)
	if _, err := callbackFederationForTest(t, f, fedSvc, noJITStart.State, ""); federationErrorCode(err) != "federation.account_not_linked" {
		t.Fatalf("jit disabled err = %v", err)
	}

	// JIT enabled provisions exactly one realm account + memberships.
	current = updateFederationProviderConfig(t, f, providerSvc, actor, current, idp, "verified_existing_user_only", true)
	jitStart := startFederationForTest(t, f, fedSvc, idp, current.ID, "example.test", redirectURI, fedClient)
	jitResult, err := callbackFederationForTest(t, f, fedSvc, jitStart.State, "")
	if err != nil {
		t.Fatalf("jit callback: %v", err)
	}
	if !jitResult.JITProvisioned || jitResult.Linked || jitResult.AccountID == "" || jitResult.Pair.SessionToken == "" {
		t.Fatalf("jit result = %+v", jitResult)
	}
	if jitResult.AccountID == fedAccount {
		t.Fatalf("jit reused unrelated account: %+v", jitResult)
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
	// Repeat login for same provider subject converges on same account/link.
	repeatStart := startFederationForTest(t, f, fedSvc, idp, current.ID, "example.test", redirectURI, fedClient)
	repeatResult, err := callbackFederationForTest(t, f, fedSvc, repeatStart.State, "")
	if err != nil {
		t.Fatalf("repeat callback: %v", err)
	}
	if repeatResult.AccountID != jitResult.AccountID || repeatResult.JITProvisioned {
		t.Fatalf("repeat result = %+v", repeatResult)
	}
	var jitAccounts int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM auth.account_identifiers
		WHERE realm_id = $1::uuid AND identifier_type = 'email' AND normalized_hash = $2 AND deleted_at IS NULL`,
		fedRealm, ceremony.HashAccountIdentifier(f.secret, "newuser@example.test")).Scan(&jitAccounts); err != nil {
		t.Fatal(err)
	}
	if jitAccounts != 1 {
		t.Fatalf("jit account duplicates = %d", jitAccounts)
	}

	// Cross-tenant link denied: verified email account exists in the realm
	// but has no membership in the connection tenant.
	tenant2Actor := actor
	tenant2Actor.TenantID = fedTenant2
	conn2, _ := createFederationProviderConnection(t, f, providerSvc, tenant2Actor, idp, "Tenant Two OIDC", "tenant-b.test", "verified_existing_user_only", false)
	idp.setIdentity("subject-cross", "cross@tenant-b.test", true)
	crossStart := startFederationForTest(t, f, fedSvc, idp, conn2.ID, "tenant-b.test", redirectURI, fedClient)
	callsBefore := idp.calls()
	if _, err := callbackFederationForTest(t, f, fedSvc, crossStart.State, ""); federationErrorCode(err) != "federation.membership_required" {
		t.Fatalf("cross-tenant link err = %v", err)
	}
	if idp.calls() != callsBefore+1 {
		t.Fatalf("provider token exchange calls = %d", idp.calls())
	}
	// Cross-tenant denied callback did not create a link row.
	crossHash, err := ceremony.HashFederationSubject(f.secret, conn2.ID, "subject-cross")
	if err != nil {
		t.Fatal(err)
	}
	if rec, err := fedRepo.LookupFederatedIdentityLoose(f.ctx, f.pool, fedRealm, conn2.ID, crossHash, false); err != nil || rec != nil {
		t.Fatalf("cross-tenant link should not exist: %+v err=%v", rec, err)
	}
}
