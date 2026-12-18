package ceremony_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func TestHTTPFederationProviderClientConstructionHasNoNetworkAndValidates(t *testing.T) {
	start := time.Now()
	client, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		MetadataURL: "http://127.0.0.1:1/.well-known/openid-configuration",
		Timeout:     time.Second,
	})
	if err != nil {
		t.Fatalf("construct client: %v", err)
	}
	if client == nil {
		t.Fatal("client is nil")
	}
	if elapsed := time.Since(start); elapsed > 300*time.Millisecond {
		t.Fatalf("construction appears to have performed network I/O: %v", elapsed)
	}
	if _, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		MetadataURL: "http://idp.example.test/.well-known/openid-configuration",
	}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("non-loopback http metadata URL err = %v", err)
	}
	if _, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		MetadataURL: "ftp://idp.example.test/metadata",
	}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("unsupported scheme err = %v", err)
	}
	if _, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		Timeout: -time.Second,
	}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("negative timeout err = %v", err)
	}
	if _, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		MaxResponseBytes: -1,
	}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("negative max bytes err = %v", err)
	}
}

func TestHTTPFederationProviderClientStrictDiscovery(t *testing.T) {
	ctx := context.Background()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                 server.URL,
			"authorization_endpoint": server.URL + "/authorize",
			"token_endpoint":         server.URL + "/token",
			"userinfo_endpoint":      server.URL + "/userinfo",
			"jwks_uri":               server.URL + "/jwks",
		})
	}))
	defer server.Close()
	client, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		MetadataURL: server.URL + "/.well-known/openid-configuration",
		Timeout:     2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	meta, err := client.Discover(ctx, "")
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if meta.Issuer != server.URL || meta.AuthorizationEndpoint != server.URL+"/authorize" ||
		meta.TokenEndpoint != server.URL+"/token" || meta.UserinfoEndpoint != server.URL+"/userinfo" {
		t.Fatalf("metadata = %+v", meta)
	}

	cases := []struct {
		name    string
		handler http.HandlerFunc
		code    string
	}{
		{"unknown field", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"issuer":"http://127.0.0.1","authorization_endpoint":"http://127.0.0.1/a","token_endpoint":"http://127.0.0.1/t","userinfo_endpoint":"http://127.0.0.1/u","unexpected":true}`))
		}, "federation.provider_contract"},
		{"missing endpoint", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"issuer":"http://127.0.0.1","authorization_endpoint":"http://127.0.0.1/a","token_endpoint":"http://127.0.0.1/t"}`))
		}, "federation.provider_contract"},
		{"malformed json", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"issuer":`))
		}, "federation.provider_contract"},
		{"trailing json", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"issuer":"http://127.0.0.1","authorization_endpoint":"http://127.0.0.1/a","token_endpoint":"http://127.0.0.1/t","userinfo_endpoint":"http://127.0.0.1/u"} {}`))
		}, "federation.provider_contract"},
		{"redirect rejected", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://elsewhere.example.test/metadata", http.StatusFound)
		}, "federation.provider_contract"},
		{"redacted error", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"secret":"provider-body-secret-value"}`))
		}, "federation.provider_contract"},
		{"oversized", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"issuer":"` + strings.Repeat("a", 4096) + `"}`))
		}, "federation.provider_contract"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			clientCfg := ceremony.HTTPFederationProviderConfig{
				MetadataURL: srv.URL, Timeout: 2 * time.Second,
			}
			if tc.name == "oversized" {
				clientCfg.MaxResponseBytes = 128
			}
			c, err := ceremony.NewHTTPFederationProviderClient(clientCfg)
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Discover(ctx, srv.URL)
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			if strings.Contains(err.Error(), "provider-body-secret-value") || strings.Contains(err.Error(), "secret") {
				t.Fatalf("error leaked provider body: %v", err)
			}
			if tc.name == "redirect rejected" && !strings.Contains(err.Error(), "redirect") {
				t.Fatalf("redirect error = %v", err)
			}
			if tc.name == "oversized" && !strings.Contains(err.Error(), "size") {
				t.Fatalf("oversized error = %v", err)
			}
		})
	}
}

func TestHTTPFederationProviderClientStrictTokenExchange(t *testing.T) {
	ctx := context.Background()
	rsaKey := fedIDTokenTestRSAKey(t, 2048)
	var sawForm map[string]string
	var tokenServer *httptest.Server
	tokenServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/jwks" {
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keys": []map[string]any{fedIDTokenTestRSAJWK("rsa-1", &rsaKey.PublicKey)},
			})
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/token" {
			http.NotFound(w, r)
			return
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
			t.Errorf("content-type = %q", r.Header.Get("Content-Type"))
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		sawForm = map[string]string{}
		for k := range r.PostForm {
			sawForm[k] = r.PostForm.Get(k)
		}
		now := time.Now().UTC()
		idToken := fedIDTokenTestSignRSA(t, "rsa-1", map[string]any{
			"iss": tokenServer.URL, "sub": "subject-1", "aud": "configured-client",
			"exp": now.Add(5 * time.Minute).Unix(), "iat": now.Add(-time.Second).Unix(),
			"nonce": "nonce-1", "email": "user@example.test", "email_verified": true,
		}, rsaKey)
		w.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "provider-access-secret", "token_type": "Bearer", "expires_in": 300,
			"scope": "openid", "id_token": idToken, "refresh_token": "provider-refresh",
		})
	}))
	defer tokenServer.Close()
	client, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		ClientID: "configured-client", ClientSecret: "configured-client-secret",
		Timeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	tok, err := client.ExchangeCode(ctx, ceremony.FederationProviderTokenRequest{
		TokenURL: tokenServer.URL + "/token", Code: "code-1",
		RedirectURI: "https://app.example.test/callback", CodeVerifier: "verifier-1",
		Issuer: tokenServer.URL, JWKSURI: tokenServer.URL + "/jwks", Nonce: "nonce-1",
		RequireVerifiedEmail: true,
	})
	if err != nil {
		t.Fatalf("exchange code: %v", err)
	}
	if tok.AccessToken != "provider-access-secret" || tok.TokenType != "Bearer" || tok.ExpiresIn != 300 ||
		tok.Scope != "openid" || tok.RefreshToken != "provider-refresh" || tok.IDToken == "" ||
		tok.IDTokenClaims == nil || tok.IDTokenClaims.Nonce != "nonce-1" || tok.IDTokenClaims.Subject != "subject-1" {
		t.Fatalf("token response = %+v", tok)
	}
	if sawForm["grant_type"] != "authorization_code" || sawForm["code"] != "code-1" ||
		sawForm["redirect_uri"] != "https://app.example.test/callback" ||
		sawForm["client_id"] != "configured-client" || sawForm["client_secret"] != "configured-client-secret" ||
		sawForm["code_verifier"] != "verifier-1" {
		t.Fatalf("token form = %+v", sawForm)
	}

	if _, err := client.ExchangeCode(ctx, ceremony.FederationProviderTokenRequest{
		TokenURL: "", Code: "code", RedirectURI: "https://app.example.test/callback",
	}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("missing token URL err = %v", err)
	}
	if _, err := client.ExchangeCode(ctx, ceremony.FederationProviderTokenRequest{
		TokenURL: tokenServer.URL + "/token", Code: "", RedirectURI: "https://app.example.test/callback",
	}); ceremony.FederationErrorCode(err) != "federation.provider_contract" {
		t.Fatalf("missing code err = %v", err)
	}

	cases := []struct {
		name    string
		handler http.HandlerFunc
		code    string
	}{
		{"unknown field", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"access_token":"secret-token-value","token_type":"Bearer","unexpected":true}`))
		}, "federation.provider_contract"},
		{"missing access token", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":300}`))
		}, "federation.provider_contract"},
		{"non bearer type", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"access_token":"secret-token-value","token_type":"Basic"}`))
		}, "federation.provider_contract"},
		{"negative expires", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"access_token":"secret-token-value","token_type":"Bearer","expires_in":-1}`))
		}, "federation.provider_contract"},
		{"redirect rejected", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://elsewhere.example.test/token", http.StatusTemporaryRedirect)
		}, "federation.provider_contract"},
		{"redacted non-200", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"provider-body-secret":"do-not-leak"}`))
		}, "federation.provider_contract"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			_, err := client.ExchangeCode(ctx, ceremony.FederationProviderTokenRequest{
				TokenURL: srv.URL + "/token", Code: "code", RedirectURI: "https://app.example.test/callback",
				ClientID: "cid", ClientSecret: "csecret",
				Issuer: tokenServer.URL, JWKSURI: tokenServer.URL + "/jwks", Nonce: "nonce-1",
			})
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			errText := fmt.Sprint(err)
			for _, sensitive := range []string{"secret-token-value", "provider-body-secret", "do-not-leak", "csecret"} {
				if strings.Contains(errText, sensitive) {
					t.Fatalf("error leaked sensitive value %q: %v", sensitive, err)
				}
			}
		})
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		_, _ = w.Write([]byte(`{"access_token":"secret-token-value","token_type":"Bearer"}`))
	}))
	defer slow.Close()
	timeoutClient, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		Timeout: 25 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = timeoutClient.ExchangeCode(ctx, ceremony.FederationProviderTokenRequest{
		TokenURL: slow.URL, Code: "code", RedirectURI: "https://app.example.test/callback",
		ClientID: "cid", ClientSecret: "csecret",
		Issuer: tokenServer.URL, JWKSURI: tokenServer.URL + "/jwks", Nonce: "nonce-1",
	})
	if ceremony.FederationErrorCode(err) != "federation.provider_timeout" {
		t.Fatalf("timeout err = %v", err)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("timeout was not bounded: %v", elapsed)
	}
}

func TestHTTPFederationProviderClientStrictUserinfo(t *testing.T) {
	ctx := context.Background()
	var sawAuth string
	userinfoServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/userinfo" {
			http.NotFound(w, r)
			return
		}
		sawAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"sub":"subject-1","email":"user@example.test","email_verified":true,"name":"Test User"}`))
	}))
	defer userinfoServer.Close()
	client, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
		Timeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := client.FetchUserinfo(ctx, ceremony.FederationProviderUserinfoRequest{
		UserinfoURL: userinfoServer.URL + "/userinfo", AccessToken: "access-token-secret-value",
	})
	if err != nil {
		t.Fatalf("fetch userinfo: %v", err)
	}
	if sawAuth != "Bearer access-token-secret-value" {
		t.Fatalf("authorization header = %q", sawAuth)
	}
	if claims.Subject != "subject-1" || claims.Email != "user@example.test" || !claims.EmailVerified || claims.Name != "Test User" {
		t.Fatalf("claims = %+v", claims)
	}

	cases := []struct {
		name    string
		handler http.HandlerFunc
		code    string
	}{
		{"unknown field", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"sub":"s","email":"e@example.test","email_verified":true,"nickname":"n"}`))
		}, "federation.provider_contract"},
		{"missing email_verified", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"sub":"s","email":"e@example.test"}`))
		}, "federation.provider_contract"},
		{"wrong email_verified type", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"sub":"s","email":"e@example.test","email_verified":"yes"}`))
		}, "federation.provider_contract"},
		{"missing subject", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"email":"e@example.test","email_verified":true}`))
		}, "federation.provider_contract"},
		{"redirect rejected", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://elsewhere.example.test/userinfo", http.StatusFound)
		}, "federation.provider_contract"},
		{"redacted non-200", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"provider-body-secret":"do-not-leak"}`))
		}, "federation.provider_contract"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			_, err := client.FetchUserinfo(ctx, ceremony.FederationProviderUserinfoRequest{
				UserinfoURL: srv.URL, AccessToken: "access-token-secret-value",
			})
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			errText := fmt.Sprint(err)
			for _, sensitive := range []string{"access-token-secret-value", "provider-body-secret", "do-not-leak"} {
				if strings.Contains(errText, sensitive) {
					t.Fatalf("error leaked sensitive value %q: %v", sensitive, err)
				}
			}
		})
	}
	if _, err := client.FetchUserinfo(ctx, ceremony.FederationProviderUserinfoRequest{
		UserinfoURL: "http://idp.example.test/userinfo", AccessToken: "token",
	}); ceremony.FederationErrorCode(err) != "federation.provider_contract" {
		t.Fatalf("non-loopback userinfo URL err = %v", err)
	}
}
