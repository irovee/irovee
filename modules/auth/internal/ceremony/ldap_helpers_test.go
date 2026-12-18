package ceremony_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

type ldapTestGatewayRequest struct {
	ConnectionID     string   `json:"connection_id"`
	Profile          string   `json:"profile"`
	BindIdentity     string   `json:"bind_identity"`
	Password         string   `json:"password"`
	SearchBase       string   `json:"search_base"`
	FilterKey        string   `json:"filter_key"`
	StableIdentifier string   `json:"stable_identifier"`
	Attributes       []string `json:"attributes"`
}

type ldapTestGateway struct {
	t           *testing.T
	srv         *httptest.Server
	mu          sync.Mutex
	calls       int
	requests    []ldapTestGatewayRequest
	rawRequests [][]byte
	authHeaders []string
	responder   func(req ldapTestGatewayRequest) (int, string)
	status      int
	body        string
}

func newLDAPTestGateway(t *testing.T, responder func(req ldapTestGatewayRequest) (int, string)) *ldapTestGateway {
	t.Helper()
	g := &ldapTestGateway{t: t, responder: responder, status: http.StatusOK, body: `{}`}
	g.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != ceremony.LDAPGatewayAuthenticatePath {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		var req ldapTestGatewayRequest
		_ = json.Unmarshal(body, &req)
		g.mu.Lock()
		g.calls++
		g.requests = append(g.requests, req)
		g.rawRequests = append(g.rawRequests, append([]byte(nil), body...))
		g.authHeaders = append(g.authHeaders, r.Header.Get("Authorization"))
		responderFn := g.responder
		status := g.status
		responseBody := g.body
		g.mu.Unlock()
		if responderFn != nil {
			status, responseBody = responderFn(req)
		}
		if status == 0 {
			status = http.StatusOK
		}
		if status >= 300 && status < 400 {
			w.Header().Set("Location", "https://elsewhere.example.test/redirect")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(responseBody))
	}))
	t.Cleanup(g.srv.Close)
	return g
}

func (g *ldapTestGateway) URL() string { return g.srv.URL }

func (g *ldapTestGateway) SetResponse(status int, body string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.responder = nil
	g.status = status
	g.body = body
}

func (g *ldapTestGateway) SetResponder(responder func(req ldapTestGatewayRequest) (int, string)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.responder = responder
}

func (g *ldapTestGateway) Calls() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.calls
}

func (g *ldapTestGateway) LastRequest() ldapTestGatewayRequest {
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.requests) == 0 {
		g.t.Fatal("gateway has no recorded requests")
	}
	return g.requests[len(g.requests)-1]
}

func (g *ldapTestGateway) LastRawRequest() []byte {
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.rawRequests) == 0 {
		g.t.Fatal("gateway has no recorded requests")
	}
	return append([]byte(nil), g.rawRequests[len(g.rawRequests)-1]...)
}

func (g *ldapTestGateway) LastAuthHeader() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.authHeaders) == 0 {
		g.t.Fatal("gateway has no recorded requests")
	}
	return g.authHeaders[len(g.authHeaders)-1]
}

func ldapTestJSONBody(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal test json: %v", err)
	}
	return string(raw)
}

func ldapTestGatewayResponseBody(t *testing.T, bindIdentity, subject, dn, email string, emailVerified bool, displayName string, groups []string, accountStatus string) string {
	t.Helper()
	return ldapTestJSONBody(t, map[string]any{
		"bind_identity":  bindIdentity,
		"subject":        subject,
		"dn":             dn,
		"email":          email,
		"email_verified": emailVerified,
		"display_name":   displayName,
		"groups":         groups,
		"account_status": accountStatus,
	})
}

func ldapTestCreateConnection(t *testing.T, f *federationFixture, actor ceremony.FederationActor, connectionKey, issuer, domain, secretRef, clientID string) *ceremony.IdentityConnectionView {
	t.Helper()
	svc, err := ceremony.NewIdentityConnectionService(f.st, ceremony.Config{TokenSecret: f.secret})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := svc.CreateIdentityConnection(f.ctx, actor, ceremony.IdentityConnectionCreateRequest{
		ConnectionKey: connectionKey, Protocol: "ldap", Issuer: issuer,
		ClientID: clientID, SecretRef: secretRef, Status: "active",
	})
	if err != nil {
		t.Fatalf("create ldap identity connection %s: %v", connectionKey, err)
	}
	dom, err := svc.AddIdentityConnectionDomain(f.ctx, actor, conn.ID, domain)
	if err != nil {
		t.Fatalf("add ldap identity domain %s: %v", domain, err)
	}
	if _, err := svc.VerifyIdentityConnectionDomain(f.ctx, actor, conn.ID, dom.ID, dom.VerificationToken); err != nil {
		t.Fatalf("verify ldap identity domain %s: %v", domain, err)
	}
	return conn
}

func ldapTestConnectionConfig(connID string) ceremony.LDAPDirectoryConnectionConfig {
	return ceremony.LDAPDirectoryConnectionConfig{
		ConnectionID:     connID,
		Profile:          ceremony.LDAPDirectoryProfileLDAP,
		SearchBase:       "ou=people,dc=example,dc=test",
		FilterKey:        "uid",
		StableIdentifier: "entryUUID",
		Attributes:       []string{"dn", "entryUUID", "uid", "mail", "displayName", "memberOf"},
		GroupAllowlist:   []string{"cn=engineering,ou=groups,dc=example,dc=test"},
		EmailLinking:     "verified_existing_user_only",
		JITProvisioning:  false,
		RedirectOrigins:  []string{"https://app.example.test"},
	}
}

func ldapTestNewGatewayClient(t *testing.T, gatewayURL string, timeout time.Duration, resolver ceremony.FederationSecretResolver) *ceremony.LDAPGatewayClient {
	t.Helper()
	client, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
		Enabled: true, GatewayURL: gatewayURL, Timeout: timeout,
		SecretResolver: resolver,
	})
	if err != nil {
		t.Fatalf("construct ldap gateway client: %v", err)
	}
	return client
}

func ldapTestNewAuthService(t *testing.T, f *federationFixture, gateway ceremony.LDAPDirectoryAuthenticator, resolver ceremony.LDAPDirectoryConfigResolver, connectionIDs, applicationIDs []string, timeout time.Duration) *ceremony.LDAPDirectoryAuthService {
	t.Helper()
	svc, err := ceremony.NewLDAPDirectoryAuthService(f.st, ceremony.LDAPDirectoryAuthServiceOptions{
		Config:                ceremony.Config{TokenSecret: f.secret},
		Enabled:               true,
		Gateway:               gateway,
		ConfigResolver:        resolver,
		AllowedConnectionIDs:  connectionIDs,
		AllowedApplicationIDs: applicationIDs,
		Timeout:               timeout,
		Now:                   func() time.Time { return f.now },
	})
	if err != nil {
		t.Fatalf("construct ldap directory auth service: %v", err)
	}
	return svc
}
