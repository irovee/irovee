package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

func writeFederationSecretFile(t *testing.T, root, rel, contents string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFederationSecretResolverEnvFileAndVaultHappyPaths(t *testing.T) {
	root := t.TempDir()
	writeFederationSecretFile(t, root, "OIDC_SECRET", "file-secret-value\n", 0o600)
	writeFederationSecretFile(t, root, "NESTED/PROVIDER_SECRET", "file-nested-value", 0o600)
	writeFederationSecretFile(t, root, "CRLF_SECRET", "file-crlf-value\r\n", 0o600)

	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Authorization") != "Bearer vault-token-secret-value" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var name, value string
		switch r.URL.Path {
		case "/v1/secrets/VAULT_SECRET":
			name, value = "VAULT_SECRET", "vault-secret-value"
		case "/v1/secrets/VAULT/NESTED":
			name, value = "VAULT/NESTED", "vault-nested-value"
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"name": name, "value": value})
	}))
	defer server.Close()

	lookup := func(key string) (string, bool) {
		if key == "IROVEE_FEDERATION_SECRET_ENV_SECRET" {
			return "env-secret-value", true
		}
		return "", false
	}
	resolver, err := authmod.NewFederationSecretResolver(authmod.FederationSecretResolverConfig{
		EnvLookup:             lookup,
		FileRoot:              root,
		VaultBaseURL:          server.URL,
		VaultToken:            "vault-token-secret-value",
		VaultTimeout:          2 * time.Second,
		VaultMaxResponseBytes: 4096,
	})
	if err != nil {
		t.Fatalf("build composite resolver: %v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("construction must not perform network I/O, calls=%d", calls.Load())
	}
	cases := []struct {
		ref  string
		want string
	}{
		{"env:IROVEE_FEDERATION_SECRET_ENV_SECRET", "env-secret-value"},
		{"file:OIDC_SECRET", "file-secret-value"},
		{"file:NESTED/PROVIDER_SECRET", "file-nested-value"},
		{"file:CRLF_SECRET", "file-crlf-value"},
		{"vault:VAULT_SECRET", "vault-secret-value"},
		{"http:VAULT/NESTED", "vault-nested-value"},
	}
	for _, tc := range cases {
		value, err := resolver(context.Background(), tc.ref)
		if err != nil {
			t.Fatalf("resolve %q: %v", tc.ref, err)
		}
		if value != tc.want {
			t.Fatalf("resolve %q = %q, want %q", tc.ref, value, tc.want)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("remote resolution calls = %d, want 2", calls.Load())
	}
}

func TestFileFederationSecretResolverFailures(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "secrets")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFederationSecretFile(t, root, "OK_SECRET", "file-ok-secret-value", 0o600)
	writeFederationSecretFile(t, root, "EMPTY_SECRET", "", 0o600)
	writeFederationSecretFile(t, root, "WHITESPACE_SECRET", " \r\n\t\n", 0o600)
	writeFederationSecretFile(t, root, "BAD_CONTROL_SECRET", "bad\x01value", 0o600)
	unreadable := writeFederationSecretFile(t, root, "UNREADABLE_SECRET", "unreadable-secret-value", 0o600)
	if err := os.Chmod(unreadable, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0o600) })
	writeFederationSecretFile(t, root, "OVERSIZED_SECRET", strings.Repeat("a", authmod.MaxFederationSecretFileBytes+1), 0o600)
	if err := os.Mkdir(filepath.Join(root, "DIR_SECRET"), 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(parent, "OUTSIDE_SECRET")
	if err := os.WriteFile(outside, []byte("outside-secret-value\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeFederationSecretFile(t, parent, "ESCAPE", "escape-secret-value", 0o600)
	if err := os.Symlink(outside, filepath.Join(root, "SYMLINK_SECRET")); err != nil {
		t.Fatalf("create symlink: %v", err)
	}
	if err := os.Symlink(parent, filepath.Join(root, "LINKDIR")); err != nil {
		t.Fatalf("create dir symlink: %v", err)
	}

	resolver, err := authmod.NewFederationSecretResolver(authmod.FederationSecretResolverConfig{FileRoot: root})
	if err != nil {
		t.Fatalf("build resolver: %v", err)
	}
	failures := []string{
		"file:MISSING_SECRET",
		"file:EMPTY_SECRET",
		"file:WHITESPACE_SECRET",
		"file:BAD_CONTROL_SECRET",
		"file:UNREADABLE_SECRET",
		"file:OVERSIZED_SECRET",
		"file:DIR_SECRET",
		"file:SYMLINK_SECRET",
		"file:LINKDIR/OUTSIDE_SECRET",
		"file:../ESCAPE",
		"file:../OUTSIDE_SECRET",
		"file:NESTED/../../ESCAPE",
		"file:/etc/passwd",
		"file:./OK_SECRET",
		"file:a//b",
		"file:lowercase_secret",
		"file:OK_SECRET?x=1",
		"file:OK_SECRET#fragment",
	}
	for _, ref := range failures {
		_, err := resolver(context.Background(), ref)
		if err == nil {
			t.Fatalf("file ref %q must fail closed", ref)
		}
		if ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
			t.Fatalf("file ref %q code = %q err=%v", ref, ceremony.FederationErrorCode(err), err)
		}
		for _, leaked := range []string{
			"file-ok-secret-value", "outside-secret-value", "escape-secret-value",
			"unreadable-secret-value", "bad\x01value",
		} {
			if strings.Contains(err.Error(), leaked) {
				t.Fatalf("file ref %q error leaked value %q: %v", ref, leaked, err)
			}
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	value, err := resolver(context.Background(), "file:OK_SECRET")
	if err != nil || value != "file-ok-secret-value" {
		t.Fatalf("valid file secret = %q err=%v", value, err)
	}

	// File refs fail closed when no allowlisted root is configured.
	noFileResolver, err := authmod.NewFederationSecretResolver(authmod.FederationSecretResolverConfig{})
	if err != nil {
		t.Fatalf("build no-file resolver: %v", err)
	}
	if _, err := noFileResolver(context.Background(), "file:OK_SECRET"); err == nil ||
		!strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unconfigured file backend err = %v", err)
	}
	// Missing/root-not-directory paths also fail closed.
	missingRootResolver, err := authmod.NewFederationSecretResolver(authmod.FederationSecretResolverConfig{
		FileRoot: filepath.Join(parent, "missing-root"),
	})
	if err != nil {
		t.Fatalf("build missing-root resolver: %v", err)
	}
	if _, err := missingRootResolver(context.Background(), "file:OK_SECRET"); err == nil {
		t.Fatal("missing file root must fail closed")
	}
}

func TestVaultFederationSecretResolverFailuresAndRedaction(t *testing.T) {
	const (
		refName    = "VALID_NAME"
		vaultToken = "vault-token-secret-value"
		secretMark = "vault-secret-response-marker"
	)
	cases := []struct {
		name       string
		handler    http.HandlerFunc
		maxBytes   int64
		timeout    time.Duration
		wantSubstr string
	}{
		{
			name: "malformed json",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"name":`))
			},
		},
		{
			name: "non object json",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`["not","an","object"]`))
			},
		},
		{
			name: "unknown field",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"name":"VALID_NAME","value":"` + secretMark + `","extra":"bad"}`))
			},
		},
		{
			name: "trailing json",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"name":"VALID_NAME","value":"` + secretMark + `"} {"x":1}`))
			},
		},
		{
			name: "missing value",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"name":"VALID_NAME"}`))
			},
		},
		{
			name: "missing name",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"value":"` + secretMark + `"}`))
			},
		},
		{
			name: "name mismatch",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"name":"OTHER_NAME","value":"` + secretMark + `"}`))
			},
		},
		{
			name: "control chars in value",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"name":"VALID_NAME","value":"bad\u0001value"}`))
			},
		},
		{
			name: "redirect rejected",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, "https://elsewhere.example.test/secret", http.StatusFound)
			},
			wantSubstr: "redirect",
		},
		{
			name: "status 500 redacted",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"secret":"` + secretMark + `","token":"` + vaultToken + `"}`))
			},
			wantSubstr: "status 500",
		},
		{
			name: "status 404",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.NotFound(w, r)
			},
			wantSubstr: "status 404",
		},
		{
			name:     "oversized response",
			maxBytes: 128,
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"name":"VALID_NAME","value":"` + strings.Repeat("x", 512) + `"}`))
			},
			wantSubstr: "size limit",
		},
		{
			name:    "timeout",
			timeout: 30 * time.Millisecond,
			handler: func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(200 * time.Millisecond)
				_, _ = w.Write([]byte(`{"name":"VALID_NAME","value":"late-value"}`))
			},
			wantSubstr: "timed out",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			timeout := tc.timeout
			if timeout == 0 {
				timeout = time.Second
			}
			resolver, err := authmod.NewFederationSecretResolver(authmod.FederationSecretResolverConfig{
				VaultBaseURL:          srv.URL,
				VaultToken:            vaultToken,
				VaultTimeout:          timeout,
				VaultMaxResponseBytes: tc.maxBytes,
			})
			if err != nil {
				t.Fatalf("build resolver: %v", err)
			}
			value, err := resolver(context.Background(), "vault:"+refName)
			if err == nil {
				t.Fatalf("vault secret must fail closed, got %q", value)
			}
			if tc.wantSubstr != "" && !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error %q must contain %q", err.Error(), tc.wantSubstr)
			}
			for _, leaked := range []string{vaultToken, secretMark, "late-value"} {
				if strings.Contains(err.Error(), leaked) {
					t.Fatalf("vault error leaked %q: %v", leaked, err)
				}
			}
		})
	}

	// Remote refs reject invalid names, traversal, query/fragment, and
	// unconfigured backends.
	resolver, err := authmod.NewFederationSecretResolver(authmod.FederationSecretResolverConfig{
		VaultBaseURL: "http://127.0.0.1:1",
		VaultToken:   vaultToken,
	})
	if err != nil {
		t.Fatalf("build resolver without network: %v", err)
	}
	for _, ref := range []string{
		"", "vault:", "http:", "vault:../ESCAPE", "vault:lowercase",
		"vault:A?x=1", "vault:A#frag", "vault:A//B", "vault:/ABS",
	} {
		_, resolveErr := resolver(context.Background(), ref)
		if resolveErr == nil {
			t.Fatalf("vault ref %q must fail closed", ref)
		}
		if strings.Contains(resolveErr.Error(), vaultToken) {
			t.Fatalf("vault ref %q error leaked token: %v", ref, resolveErr)
		}
	}
	noVault, err := authmod.NewFederationSecretResolver(authmod.FederationSecretResolverConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := noVault(context.Background(), "vault:VALID_NAME"); err == nil ||
		!strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unconfigured vault backend err = %v", err)
	}
	if _, err := noVault(context.Background(), "http:VALID_NAME"); err == nil ||
		!strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unconfigured http alias err = %v", err)
	}
}

func TestFederationSecretResolverCompositePrecedenceAndNoFallback(t *testing.T) {
	root := t.TempDir()
	writeFederationSecretFile(t, root, "SHARED", "file-shared-value", 0o600)
	lookup := func(key string) (string, bool) {
		switch key {
		case "IROVEE_FEDERATION_SECRET_SHARED":
			return "env-shared-value", true
		case "IROVEE_FEDERATION_SECRET_OTHER":
			return "env-other-value", true
		default:
			return "", false
		}
	}
	resolver, err := authmod.NewFederationSecretResolver(authmod.FederationSecretResolverConfig{
		EnvLookup: lookup,
		FileRoot:  root,
	})
	if err != nil {
		t.Fatal(err)
	}
	envValue, err := resolver(context.Background(), "env:IROVEE_FEDERATION_SECRET_SHARED")
	if err != nil || envValue != "env-shared-value" {
		t.Fatalf("env shared = %q err=%v", envValue, err)
	}
	fileValue, err := resolver(context.Background(), "file:SHARED")
	if err != nil || fileValue != "file-shared-value" {
		t.Fatalf("file shared = %q err=%v", fileValue, err)
	}
	// A missing ref in one backend never falls back to another backend.
	noFallback := []string{
		"env:IROVEE_FEDERATION_SECRET_MISSING",
		"file:MISSING",
		"ftp:SHARED",
		"secret:SHARED",
		"ENV:IROVEE_FEDERATION_SECRET_SHARED",
		"IROVEE_FEDERATION_SECRET_SHARED",
		"env:",
		"http:SHARED",
		"vault:SHARED",
	}
	for _, ref := range noFallback {
		if _, err := resolver(context.Background(), ref); err == nil {
			t.Fatalf("composite ref %q must fail closed", ref)
		}
	}

	// Row-level secret_ref failure must never fall back to the global default.
	identityResolver, err := ceremony.NewIdentityConnectionProviderResolver(ceremony.IdentityConnectionProviderResolverConfig{
		MetadataURL:    "https://idp.example.test/.well-known/openid-configuration",
		JWKSURI:        "https://idp.example.test/jwks",
		ClientID:       "provider-client",
		ClientSecret:   "global-default-secret-value",
		SecretResolver: resolver,
	})
	if err != nil {
		t.Fatalf("build identity resolver: %v", err)
	}
	settings, err := identityResolver(context.Background(), &store.IdentityConnectionRow{
		ID: "0198f1a4-7c0e-7c31-8c31-8c318c318c31", Protocol: "oidc",
		Issuer: "https://idp.example.test", SecretRef: "file:MISSING",
	})
	if err == nil {
		t.Fatalf("row secret_ref failure fell back to default: %+v", settings)
	}
	if settings.ClientSecret != "" {
		t.Fatalf("row secret_ref failure returned a client secret: %+v", settings)
	}
	if strings.Contains(err.Error(), "global-default-secret-value") {
		t.Fatalf("row resolver error leaked default secret: %v", err)
	}
	// A resolved row secret overrides the global default.
	settings, err = identityResolver(context.Background(), &store.IdentityConnectionRow{
		ID: "0198f1a4-7c0e-7c31-8c31-8c318c318c31", Protocol: "oidc",
		Issuer: "https://idp.example.test", SecretRef: "file:SHARED",
	})
	if err != nil || settings.ClientSecret != "file-shared-value" {
		t.Fatalf("row resolved secret = %+v err=%v", settings, err)
	}
}

func TestRuntimeFederationConfigSecretBackendKeysAndFailClosed(t *testing.T) {
	clearFederationConfigEnv(t)
	root := t.TempDir()
	writeFederationSecretFile(t, root, "FILE_SECRET", "file-config-secret-value", 0o600)
	file := map[string]string{
		"federation_secrets_dir":              root,
		"federation_vault_base_url":           "https://secrets.example.test/base/",
		"federation_vault_token":              "vault-token-secret-value",
		"federation_vault_timeout":            "15s",
		"federation_vault_max_response_bytes": "4096",
		"auth_federation_client_id":           "file-client",
		"auth_federation_client_secret":       "file-client-secret",
	}
	cfg, err := authmod.RuntimeFederationConfigFrom(file)
	if err != nil {
		t.Fatalf("secret backend file config: %v", err)
	}
	if !cfg.Enabled || cfg.SecretsDir != root ||
		cfg.VaultBaseURL != "https://secrets.example.test/base/" ||
		cfg.VaultToken != "vault-token-secret-value" ||
		cfg.VaultTimeout != 15*time.Second || cfg.VaultMaxResponseBytes != 4096 {
		t.Fatalf("secret backend config mismatch: %+v", cfg)
	}
	opts, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{Federation: cfg})
	if err != nil {
		t.Fatalf("build options with secret backend config: %v", err)
	}
	if opts.FederationSecretResolver == nil {
		t.Fatal("federation secret resolver was not built")
	}
	value, err := opts.FederationSecretResolver(context.Background(), "file:FILE_SECRET")
	if err != nil || value != "file-config-secret-value" {
		t.Fatalf("wired resolver file value = %q err=%v", value, err)
	}

	// Defaults apply when the vault timeout/max bytes keys are absent.
	dirOnly, err := authmod.RuntimeFederationConfigFrom(map[string]string{"federation_secrets_dir": root})
	if err != nil {
		t.Fatalf("dir-only secret config: %v", err)
	}
	if !dirOnly.Enabled || dirOnly.VaultTimeout != authmod.DefaultFederationSecretVaultTimeout ||
		dirOnly.VaultMaxResponseBytes != authmod.DefaultFederationSecretVaultMaxResponseBytes ||
		dirOnly.VaultBaseURL != "" || dirOnly.VaultToken != "" {
		t.Fatalf("dir-only secret config mismatch: %+v", dirOnly)
	}

	// Environment wins over file keys.
	t.Setenv("IROVEE_FEDERATION_VAULT_TOKEN", "env-vault-token-value")
	t.Setenv("IROVEE_FEDERATION_VAULT_TIMEOUT", "20s")
	t.Setenv("IROVEE_FEDERATION_VAULT_MAX_RESPONSE_BYTES", "8192")
	cfg, err = authmod.RuntimeFederationConfigFrom(file)
	if err != nil {
		t.Fatalf("env-over-file secret config: %v", err)
	}
	if cfg.VaultToken != "env-vault-token-value" || cfg.VaultTimeout != 20*time.Second ||
		cfg.VaultMaxResponseBytes != 8192 || cfg.SecretsDir != root {
		t.Fatalf("env-over-file secret config mismatch: %+v", cfg)
	}
	clearFederationConfigEnv(t)

	cases := []struct {
		name       string
		file       map[string]string
		wantSubstr string
		secret     string
	}{
		{"url without token", map[string]string{"federation_vault_base_url": "https://secrets.example.test"}, "federation_vault_token", "vault-token-secret-value"},
		{"token without url", map[string]string{"federation_vault_token": "vault-token-secret-value"}, "federation_vault_base_url", "vault-token-secret-value"},
		{"timeout only", map[string]string{"federation_vault_timeout": "10s"}, "federation_vault_base_url", ""},
		{"max bytes only", map[string]string{"federation_vault_max_response_bytes": "4096"}, "federation_vault_base_url", ""},
		{"ftp base url", map[string]string{
			"federation_vault_base_url": "ftp://secrets.example.test", "federation_vault_token": "vault-token-secret-value",
		}, "federation_vault_base_url", "vault-token-secret-value"},
		{"non-loopback http base url", map[string]string{
			"federation_vault_base_url": "http://secrets.example.test", "federation_vault_token": "vault-token-secret-value",
		}, "federation_vault_base_url", "vault-token-secret-value"},
		{"userinfo base url", map[string]string{
			"federation_vault_base_url": "https://u:p@secrets.example.test", "federation_vault_token": "vault-token-secret-value",
		}, "federation_vault_base_url", "vault-token-secret-value"},
		{"query base url", map[string]string{
			"federation_vault_base_url": "https://secrets.example.test?x=1", "federation_vault_token": "vault-token-secret-value",
		}, "federation_vault_base_url", "vault-token-secret-value"},
		{"invalid timeout", map[string]string{
			"federation_vault_base_url": "https://secrets.example.test", "federation_vault_token": "vault-token-secret-value",
			"federation_vault_timeout": "soon",
		}, "federation_vault_timeout", "vault-token-secret-value"},
		{"zero timeout", map[string]string{
			"federation_vault_base_url": "https://secrets.example.test", "federation_vault_token": "vault-token-secret-value",
			"federation_vault_timeout": "0s",
		}, "federation_vault_timeout", "vault-token-secret-value"},
		{"timeout over bound", map[string]string{
			"federation_vault_base_url": "https://secrets.example.test", "federation_vault_token": "vault-token-secret-value",
			"federation_vault_timeout": "3m",
		}, "federation_vault_timeout", "vault-token-secret-value"},
		{"invalid max bytes", map[string]string{
			"federation_vault_base_url": "https://secrets.example.test", "federation_vault_token": "vault-token-secret-value",
			"federation_vault_max_response_bytes": "many",
		}, "federation_vault_max_response_bytes", "vault-token-secret-value"},
		{"zero max bytes", map[string]string{
			"federation_vault_base_url": "https://secrets.example.test", "federation_vault_token": "vault-token-secret-value",
			"federation_vault_max_response_bytes": "0",
		}, "federation_vault_max_response_bytes", "vault-token-secret-value"},
		{"max bytes over bound", map[string]string{
			"federation_vault_base_url": "https://secrets.example.test", "federation_vault_token": "vault-token-secret-value",
			"federation_vault_max_response_bytes": "999999999",
		}, "federation_vault_max_response_bytes", "vault-token-secret-value"},
		{"token control chars", map[string]string{
			"federation_vault_base_url": "https://secrets.example.test",
			"federation_vault_token":    "vault-token-secret-value\x01",
		}, "federation_vault_token", "vault-token-secret-value"},
		{"secrets dir control chars", map[string]string{
			"federation_secrets_dir": "/tmp/secrets\x00bad",
		}, "federation_secrets_dir", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := authmod.RuntimeFederationConfigFrom(tc.file)
			if err == nil {
				t.Fatalf("config %+v must fail load", tc.file)
			}
			if tc.wantSubstr != "" && !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error %q must contain %q", err.Error(), tc.wantSubstr)
			}
			if tc.secret != "" && strings.Contains(err.Error(), tc.secret) {
				t.Fatalf("error leaked secret value: %v", err)
			}
		})
	}

	// Manually constructed invalid secret-backend config fails BuildWave5MountOptions closed.
	manual := []authmod.RuntimeFederationConfig{
		{Enabled: true, RequireVerifiedEmail: true, VaultBaseURL: "https://secrets.example.test"},
		{Enabled: true, RequireVerifiedEmail: true, VaultToken: "manual-vault-token-secret"},
		{Enabled: true, RequireVerifiedEmail: true, VaultBaseURL: "http://secrets.example.test", VaultToken: "manual-vault-token-secret"},
		{Enabled: true, RequireVerifiedEmail: true, VaultTimeout: 3 * time.Minute},
		{Enabled: true, RequireVerifiedEmail: true, VaultMaxResponseBytes: authmod.MaxFederationSecretVaultMaxResponseBytes + 1},
	}
	for _, fed := range manual {
		_, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{Federation: fed})
		if err == nil {
			t.Fatalf("invalid manual secret backend config must fail build: %+v", fed)
		}
		if strings.Contains(err.Error(), "manual-vault-token-secret") {
			t.Fatalf("manual build error leaked vault token: %v", err)
		}
	}
}
