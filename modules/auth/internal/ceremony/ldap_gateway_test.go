package ceremony_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	ldapTestConnectionID = "0198f1a4-7c0e-7c11-8c11-8c118c118c11"
	ldapTestGatewayURL   = "http://127.0.0.1:8080"
)

func ldapTestValidGatewayRequest() ceremony.LDAPDirectoryAuthenticationRequest {
	return ceremony.LDAPDirectoryAuthenticationRequest{
		ConnectionID:     ldapTestConnectionID,
		Profile:          ceremony.LDAPDirectoryProfileLDAP,
		BindIdentity:     " Alice@Example.Test ",
		Password:         "P@ssw0rd-gateway-do-not-leak",
		SearchBase:       "ou=people,dc=example,dc=test",
		FilterKey:        "uid",
		StableIdentifier: "entryUUID",
		Attributes:       []string{"dn", "entryUUID", "uid", "mail", "displayName", "memberOf"},
		GroupAllowlist:   []string{"cn=engineering,ou=groups,dc=example,dc=test"},
	}
}

func TestLDAPDirectoryGatewayClientConstructionAndURLPolicy(t *testing.T) {
	start := time.Now()
	client, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
		Enabled: true, GatewayURL: ldapTestGatewayURL, Timeout: time.Second,
	})
	if err != nil || client == nil {
		t.Fatalf("construct loopback client: client=%v err=%v", client, err)
	}
	if elapsed := time.Since(start); elapsed > 300*time.Millisecond {
		t.Fatalf("construction appears to have performed network I/O: %v", elapsed)
	}
	if client.Protocol() != ceremony.FederationProtocolLDAP {
		t.Fatalf("gateway client protocol = %s", client.Protocol())
	}
	validURLs := []string{
		"https://gateway.example.test",
		"https://gateway.example.test/",
		"http://localhost:8080",
		"http://127.0.0.1:8080",
		"http://[::1]:8080",
	}
	for _, raw := range validURLs {
		if _, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
			Enabled: true, GatewayURL: raw,
		}); err != nil {
			t.Fatalf("valid gateway URL %q rejected: %v", raw, err)
		}
	}
	invalidURLs := []string{
		"",
		"http://gateway.example.test",
		"ftp://gateway.example.test",
		"https://user:pass@gateway.example.test",
		"https://gateway.example.test?x=1",
		"https://gateway.example.test#fragment",
		"https://gateway.example.test/custom/path",
		"https://gateway.example.test\r\nX-Injected: 1",
	}
	for _, raw := range invalidURLs {
		if _, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
			Enabled: true, GatewayURL: raw,
		}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
			t.Fatalf("gateway URL %q err = %v code=%q", raw, err, ceremony.FederationErrorCode(err))
		}
	}
	if _, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
		GatewayURL: ldapTestGatewayURL,
	}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("disabled gateway client err = %v", err)
	}
	for _, cfg := range []ceremony.LDAPGatewayClientConfig{
		{Enabled: true, GatewayURL: ldapTestGatewayURL, Timeout: -time.Second},
		{Enabled: true, GatewayURL: ldapTestGatewayURL, Timeout: ceremony.MaxLDAPGatewayTimeout + time.Second},
		{Enabled: true, GatewayURL: ldapTestGatewayURL, MaxRequestBytes: -1},
		{Enabled: true, GatewayURL: ldapTestGatewayURL, MaxRequestBytes: ceremony.MaxLDAPGatewayMaxRequestBytes + 1},
		{Enabled: true, GatewayURL: ldapTestGatewayURL, MaxResponseBytes: -1},
		{Enabled: true, GatewayURL: ldapTestGatewayURL, MaxResponseBytes: ceremony.MaxLDAPGatewayMaxResponseBytes + 1},
		{Enabled: true, GatewayURL: ldapTestGatewayURL, CredentialSecretRef: "env:IROVEE_FEDERATION_SECRET_LDAP_GATEWAY"},
	} {
		if _, err := ceremony.NewLDAPDirectoryGatewayClient(cfg); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
			t.Fatalf("invalid gateway config accepted: cfg=%+v err=%v", cfg, err)
		}
	}
}

func TestLDAPDirectoryGatewayClientStrictRequestAndResponse(t *testing.T) {
	ctx := context.Background()
	allowedGroup := "cn=engineering,ou=groups,dc=example,dc=test"
	disallowedGroup := "cn=platform-admins,ou=groups,dc=example,dc=test"
	validResponse := ldapTestGatewayResponseBody(t,
		"alice@example.test", "entry-alice", "uid=alice,ou=people,dc=example,dc=test",
		"Alice@Example.Test", true, "Alice Example",
		[]string{disallowedGroup, allowedGroup, allowedGroup}, "active")
	g := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) {
		return http.StatusOK, validResponse
	})
	var mu sync.Mutex
	var seenRefs []string
	resolver := func(_ context.Context, secretRef string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		seenRefs = append(seenRefs, secretRef)
		return "gateway-bearer-secret-value", nil
	}
	client, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
		Enabled: true, GatewayURL: g.URL(), Timeout: 2 * time.Second,
		SecretResolver: resolver, CredentialSecretRef: "env:IROVEE_FEDERATION_SECRET_LDAP_GATEWAY",
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Authenticate(ctx, ldapTestValidGatewayRequest())
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if result.BindIdentity != "alice@example.test" || result.Subject != "entry-alice" ||
		result.DistinguishedName != "uid=alice,ou=people,dc=example,dc=test" ||
		result.Email != "alice@example.test" || !result.EmailVerified ||
		result.DisplayName != "Alice Example" || result.AccountStatus != "active" ||
		len(result.Groups) != 1 || result.Groups[0] != allowedGroup ||
		result.AuthenticatedAt.IsZero() {
		t.Fatalf("result = %+v", result)
	}
	if got := g.LastAuthHeader(); got != "Bearer gateway-bearer-secret-value" {
		t.Fatalf("authorization header = %q", got)
	}
	lastReq := g.LastRequest()
	if lastReq.ConnectionID != ldapTestConnectionID || lastReq.Profile != "ldap" ||
		lastReq.BindIdentity != "alice@example.test" ||
		lastReq.Password != "P@ssw0rd-gateway-do-not-leak" ||
		lastReq.SearchBase != "ou=people,dc=example,dc=test" ||
		lastReq.FilterKey != "uid" || lastReq.StableIdentifier != "entryUUID" ||
		len(lastReq.Attributes) != 6 || len(lastReq.Attributes) != len(ldapTestValidGatewayRequest().Attributes) {
		t.Fatalf("gateway request = %+v", lastReq)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(g.LastRawRequest(), &raw); err != nil {
		t.Fatal(err)
	}
	expectedKeys := map[string]bool{
		"connection_id": true, "profile": true, "bind_identity": true, "password": true,
		"search_base": true, "filter_key": true, "stable_identifier": true, "attributes": true,
	}
	if len(raw) != len(expectedKeys) {
		t.Fatalf("request raw keys = %v", raw)
	}
	for key := range raw {
		if !expectedKeys[key] {
			t.Fatalf("unexpected request field %q", key)
		}
	}
	for _, forbidden := range []string{"filter", "filter_template", "query", "ldap_filter"} {
		if _, ok := raw[forbidden]; ok {
			t.Fatalf("request contains forbidden field %q", forbidden)
		}
	}
	mu.Lock()
	if len(seenRefs) != 1 || seenRefs[0] != "env:IROVEE_FEDERATION_SECRET_LDAP_GATEWAY" {
		t.Fatalf("resolved secret refs = %v", seenRefs)
	}
	mu.Unlock()

	// Per-request secret ref override resolves through the same allowlisted resolver.
	overrideReq := ldapTestValidGatewayRequest()
	overrideReq.CredentialSecretRef = "vault:ldap/gateway"
	if _, err := client.Authenticate(ctx, overrideReq); err != nil {
		t.Fatalf("override authenticate: %v", err)
	}
	mu.Lock()
	if len(seenRefs) != 2 || seenRefs[1] != "vault:ldap/gateway" {
		t.Fatalf("override resolved refs = %v", seenRefs)
	}
	mu.Unlock()

	// No configured credential sends no Authorization header.
	noCredGateway := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) { return 200, validResponse })
	noCredClient := ldapTestNewGatewayClient(t, noCredGateway.URL(), 2*time.Second, nil)
	if _, err := noCredClient.Authenticate(ctx, ldapTestValidGatewayRequest()); err != nil {
		t.Fatalf("no-credential authenticate: %v", err)
	}
	if got := noCredGateway.LastAuthHeader(); got != "" {
		t.Fatalf("no-credential authorization header = %q", got)
	}
}

func TestLDAPDirectoryGatewayClientStrictResponseRejections(t *testing.T) {
	ctx := context.Background()
	valid := ldapTestGatewayResponseBody(t,
		"alice@example.test", "entry-alice", "uid=alice,ou=people,dc=example,dc=test",
		"alice@example.test", true, "Alice", nil, "active")
	duplicate := strings.Replace(valid, `"account_status":"active"`, `"account_status":"active","account_status":"active"`, 1)
	unknown := strings.TrimSuffix(valid, "}") + `,"unexpected":"provider-body-secret-do-not-leak"}`
	trailing := valid + ` {}`
	cases := []struct {
		name string
		body string
		code string
	}{
		{"unknown field", unknown, "federation.provider_contract"},
		{"trailing json", trailing, "federation.provider_contract"},
		{"duplicate key", duplicate, "federation.provider_contract"},
		{"malformed json", `{"bind_identity":`, "federation.provider_contract"},
		{"non-object json", `[]`, "federation.provider_contract"},
		{"missing bind_identity", `{"subject":"s","dn":"uid=s","email":"a@example.test","email_verified":true,"account_status":"active"}`, "federation.provider_contract"},
		{"missing subject", `{"bind_identity":"alice@example.test","dn":"uid=a","email":"a@example.test","email_verified":true,"account_status":"active"}`, "federation.provider_contract"},
		{"missing dn", `{"bind_identity":"alice@example.test","subject":"s","email":"a@example.test","email_verified":true,"account_status":"active"}`, "federation.provider_contract"},
		{"missing email", `{"bind_identity":"alice@example.test","subject":"s","dn":"uid=a","email_verified":true,"account_status":"active"}`, "federation.provider_contract"},
		{"missing email_verified", `{"bind_identity":"alice@example.test","subject":"s","dn":"uid=a","email":"a@example.test","account_status":"active"}`, "federation.provider_contract"},
		{"missing account_status", `{"bind_identity":"alice@example.test","subject":"s","dn":"uid=a","email":"a@example.test","email_verified":true}`, "federation.provider_contract"},
		{"null required field", `{"bind_identity":null,"subject":"s","dn":"uid=a","email":"a@example.test","email_verified":true,"account_status":"active"}`, "federation.provider_contract"},
		{"wrong email_verified type", `{"bind_identity":"alice@example.test","subject":"s","dn":"uid=a","email":"a@example.test","email_verified":"yes","account_status":"active"}`, "federation.provider_contract"},
		{"mismatched bind identity", ldapTestGatewayResponseBody(t, "bob@example.test", "entry-bob", "uid=bob,ou=people,dc=example,dc=test", "alice@example.test", true, "Bob", nil, "active"), "federation.subject_mismatch"},
		{"invalid email", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "not-an-email", true, "Alice", nil, "active"), "federation.provider_contract"},
		{"control subject", ldapTestGatewayResponseBody(t, "alice@example.test", "subject\x00bad", "uid=alice", "alice@example.test", true, "Alice", nil, "active"), "federation.provider_contract"},
		{"oversized subject", ldapTestGatewayResponseBody(t, "alice@example.test", strings.Repeat("s", 513), "uid=alice", "alice@example.test", true, "Alice", nil, "active"), "federation.provider_contract"},
		{"disabled status", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "alice@example.test", true, "Alice", nil, "disabled"), "federation.directory_account_disabled"},
		{"suspended status", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "alice@example.test", true, "Alice", nil, "suspended"), "federation.directory_account_disabled"},
		{"locked status", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "alice@example.test", true, "Alice", nil, "locked"), "federation.directory_account_locked"},
		{"unknown status", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "alice@example.test", true, "Alice", nil, "unknown"), "federation.directory_identity_not_found"},
		{"not_found status", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "alice@example.test", true, "Alice", nil, "not_found"), "federation.directory_identity_not_found"},
		{"invalid status", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "alice@example.test", true, "Alice", nil, "weird"), "federation.provider_contract"},
		{"too many groups", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "alice@example.test", true, "Alice", make([]string, 65), "active"), "federation.provider_contract"},
		{"oversized group value", ldapTestGatewayResponseBody(t, "alice@example.test", "entry-alice", "uid=alice", "alice@example.test", true, "Alice", []string{strings.Repeat("g", 257)}, "active"), "federation.provider_contract"},
		{"deep json", strings.Repeat("[", 64) + strings.Repeat("]", 64), "federation.provider_contract"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) { return 200, tc.body })
			client := ldapTestNewGatewayClient(t, g.URL(), 2*time.Second, nil)
			_, err := client.Authenticate(ctx, ldapTestValidGatewayRequest())
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			errText := err.Error()
			for _, sensitive := range []string{
				"P@ssw0rd-gateway-do-not-leak", "provider-body-secret-do-not-leak",
				"gateway-bearer-secret-value", "alice@example.test", "entry-alice",
			} {
				if strings.Contains(errText, sensitive) {
					t.Fatalf("error leaked sensitive value %q: %v", sensitive, err)
				}
			}
		})
	}
}

func TestLDAPDirectoryGatewayClientHTTPStatusesTimeoutAndBounds(t *testing.T) {
	ctx := context.Background()
	valid := ldapTestGatewayResponseBody(t,
		"alice@example.test", "entry-alice", "uid=alice,ou=people,dc=example,dc=test",
		"alice@example.test", true, "Alice", nil, "active")
	statusCases := []struct {
		name   string
		status int
		code   string
	}{
		{"redirect rejected", http.StatusFound, "federation.provider_contract"},
		{"bad request", http.StatusBadRequest, "federation.provider_contract"},
		{"wrong password", http.StatusUnauthorized, "federation.directory_credentials_invalid"},
		{"disabled", http.StatusForbidden, "federation.directory_account_disabled"},
		{"unknown identity", http.StatusNotFound, "federation.directory_identity_not_found"},
		{"locked", http.StatusLocked, "federation.directory_account_locked"},
		{"rate limited", http.StatusTooManyRequests, "federation.rate_limited"},
		{"server error", http.StatusInternalServerError, "federation.provider_unavailable"},
		{"unavailable", http.StatusServiceUnavailable, "federation.provider_unavailable"},
	}
	for _, tc := range statusCases {
		t.Run(tc.name, func(t *testing.T) {
			g := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) {
				return tc.status, `{"provider-body-secret":"do-not-leak"}`
			})
			client := ldapTestNewGatewayClient(t, g.URL(), 2*time.Second, nil)
			_, err := client.Authenticate(ctx, ldapTestValidGatewayRequest())
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			if strings.Contains(err.Error(), "provider-body-secret") || strings.Contains(err.Error(), "do-not-leak") {
				t.Fatalf("error leaked response body: %v", err)
			}
			if tc.status == http.StatusFound && !strings.Contains(err.Error(), "redirect") {
				t.Fatalf("redirect error = %v", err)
			}
		})
	}

	// Oversized response.
	oversized := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) {
		return 200, `{"bind_identity":"` + strings.Repeat("a", 2048) + `"}`
	})
	oversizedClient, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
		Enabled: true, GatewayURL: oversized.URL(), Timeout: 2 * time.Second, MaxResponseBytes: 128,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := oversizedClient.Authenticate(ctx, ldapTestValidGatewayRequest()); ceremony.FederationErrorCode(err) != "federation.provider_contract" || !strings.Contains(err.Error(), "size") {
		t.Fatalf("oversized response err = %v", err)
	}

	// Oversized request fails before network I/O.
	smallReqGateway := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) { return 200, valid })
	smallReqClient, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
		Enabled: true, GatewayURL: smallReqGateway.URL(), Timeout: 2 * time.Second, MaxRequestBytes: 64,
	})
	if err != nil {
		t.Fatal(err)
	}
	overflowReq := ldapTestValidGatewayRequest()
	overflowReq.Password = strings.Repeat("p", 1024)
	if _, err := smallReqClient.Authenticate(ctx, overflowReq); ceremony.FederationErrorCode(err) != "federation.invalid_request" {
		t.Fatalf("oversized request err = %v", err)
	}
	if smallReqGateway.Calls() != 0 {
		t.Fatalf("oversized request made %d gateway calls", smallReqGateway.Calls())
	}

	// Timeout.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(valid))
	}))
	defer slow.Close()
	timeoutClient := ldapTestNewGatewayClient(t, slow.URL, 25*time.Millisecond, nil)
	start := time.Now()
	if _, err := timeoutClient.Authenticate(ctx, ldapTestValidGatewayRequest()); ceremony.FederationErrorCode(err) != "federation.provider_timeout" {
		t.Fatalf("timeout err = %v", err)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("timeout was not bounded: %v", elapsed)
	}
}

func TestLDAPDirectoryGatewayClientPrevalidationNoFilterInjectionAndSecretsFailClosed(t *testing.T) {
	ctx := context.Background()
	g := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) {
		return 200, ldapTestGatewayResponseBody(t,
			"alice@example.test", "entry-alice", "uid=alice,ou=people,dc=example,dc=test",
			"alice@example.test", true, "Alice", nil, "active")
	})
	client := ldapTestNewGatewayClient(t, g.URL(), 2*time.Second, nil)
	cases := []struct {
		name   string
		mutate func(*ceremony.LDAPDirectoryAuthenticationRequest)
		code   string
	}{
		{"empty password anonymous rejected", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.Password = "" }, "federation.directory_credentials_invalid"},
		{"overlong password", func(r *ceremony.LDAPDirectoryAuthenticationRequest) {
			r.Password = strings.Repeat("p", ceremony.LDAPDirectoryMaxPasswordLength+1)
		}, "federation.invalid_request"},
		{"filter injection identity", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.BindIdentity = "*)(uid=*)" }, "federation.directory_identity_invalid"},
		{"control identity", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.BindIdentity = "alice\r\n" }, "federation.directory_identity_invalid"},
		{"invalid filter key", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.FilterKey = "(uid=*)" }, "federation.connection_invalid"},
		{"unknown filter key", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.FilterKey = "userPassword" }, "federation.connection_invalid"},
		{"filter injection search base", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.SearchBase = "ou=people)(uid=*" }, "federation.connection_invalid"},
		{"malformed search base", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.SearchBase = "not-a-dn" }, "federation.connection_invalid"},
		{"unknown attribute", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.Attributes = []string{"userPassword"} }, "federation.connection_invalid"},
		{"empty attributes", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.Attributes = nil }, "federation.connection_invalid"},
		{"unknown stable identifier", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.StableIdentifier = "userPassword" }, "federation.connection_invalid"},
		{"unknown profile", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.Profile = "ldaps" }, "federation.connection_invalid"},
		{"unsafe connection id", func(r *ceremony.LDAPDirectoryAuthenticationRequest) { r.ConnectionID = "bad connection id" }, "federation.invalid_request"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := ldapTestValidGatewayRequest()
			tc.mutate(&req)
			_, err := client.Authenticate(ctx, req)
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			if err != nil && strings.Contains(err.Error(), req.Password) && req.Password != "" {
				t.Fatalf("error leaked password: %v", err)
			}
			if g.Calls() != 0 {
				t.Fatalf("prevalidation failure reached gateway %d times", g.Calls())
			}
		})
	}

	// Missing resolver for per-request secret ref fails closed without I/O.
	req := ldapTestValidGatewayRequest()
	req.CredentialSecretRef = "env:IROVEE_FEDERATION_SECRET_LDAP_GATEWAY"
	if _, err := client.Authenticate(ctx, req); ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
		t.Fatalf("missing resolver err = %v", err)
	}
	if g.Calls() != 0 {
		t.Fatalf("missing resolver reached gateway %d times", g.Calls())
	}

	// Resolver errors/empty/control secrets fail closed without leaking values.
	resolverCases := []struct {
		name   string
		secret string
		err    error
	}{
		{"resolver error", "", context.Canceled},
		{"empty secret", "", nil},
		{"whitespace secret", "   ", nil},
		{"control secret", "token\ninjected", nil},
		{"space secret", "token with space", nil},
	}
	for _, tc := range resolverCases {
		t.Run(tc.name, func(t *testing.T) {
			callCount := 0
			resolver := func(context.Context, string) (string, error) {
				callCount++
				return tc.secret, tc.err
			}
			c, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
				Enabled: true, GatewayURL: g.URL(), Timeout: 2 * time.Second,
				SecretResolver: resolver,
			})
			if err != nil {
				t.Fatal(err)
			}
			r := ldapTestValidGatewayRequest()
			r.CredentialSecretRef = "env:IROVEE_FEDERATION_SECRET_LDAP_GATEWAY"
			_, err = c.Authenticate(ctx, r)
			if ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
				t.Fatalf("err = %v", err)
			}
			if callCount != 1 {
				t.Fatalf("resolver calls = %d", callCount)
			}
			if trimmed := strings.TrimSpace(tc.secret); trimmed != "" && strings.Contains(err.Error(), trimmed) {
				t.Fatalf("error leaked secret: %v", err)
			}
			if g.Calls() != 0 {
				t.Fatalf("credential failure reached gateway %d times", g.Calls())
			}
		})
	}

	// Invalid secret reference shape fails closed.
	badRef := ldapTestValidGatewayRequest()
	badRef.CredentialSecretRef = "env:id with spaces"
	if _, err := client.Authenticate(ctx, badRef); ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
		t.Fatalf("bad secret ref err = %v", err)
	}
}
