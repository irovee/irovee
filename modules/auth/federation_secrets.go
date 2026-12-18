package auth

// Federation secret-reference resolvers beyond the allowlisted environment
// backend.
//
// identity_connections.secret_ref supports four schemes:
//
//	env:IROVEE_FEDERATION_SECRET_<ALLOWLIST>   allowlisted environment variable
//	file:<RELATIVE_PATH>                       regular file under configured root
//	vault:<SECRET_NAME>                        strict remote HTTP secret fetch
//	http:<SECRET_NAME>                         alias for vault:<SECRET_NAME>
//
// File references are resolved only when IROVEE_FEDERATION_SECRETS_DIR /
// federation_secrets_dir is configured. Names use the strict allowlist
// ^[A-Z0-9_./-]{1,128}$ with no empty, "." or ".." path segments, query, or
// fragment. Symlinks, non-regular files, oversized files, and unreadable
// files fail closed.
//
// Remote references resolve through GET {base}/v1/secrets/{name} with a
// strict fixed-shape JSON response of {"name":"...","value":"..."} and
// Authorization: Bearer <token>. HTTPS is required except for loopback hosts;
// redirects are rejected; responses are bounded and decoded strictly.
// Construction performs no network I/O and never reads secret files. Error
// messages never contain secret values, provider tokens, response bodies, or
// file contents.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	FederationSecretSchemeEnv   = "env:"
	FederationSecretSchemeFile  = "file:"
	FederationSecretSchemeVault = "vault:"
	FederationSecretSchemeHTTP  = "http:"

	DefaultFederationSecretVaultTimeout          = 10 * time.Second
	MaxFederationSecretVaultTimeout              = 2 * time.Minute
	DefaultFederationSecretVaultMaxResponseBytes = 64 << 10
	MaxFederationSecretVaultMaxResponseBytes     = 1 << 20
	MaxFederationSecretFileBytes                 = 64 << 10

	federationSecretRefNamePattern = `^[A-Z0-9_./-]{1,128}$`
	federationSecretVaultUserAgent = "irovee-auth-federation-secret/1"
	federationSecretVaultPath      = "/v1/secrets/"
)

var federationSecretRefNameRegexp = regexp.MustCompile(federationSecretRefNamePattern)

// FederationSecretResolverConfig configures the composite federation secret
// resolver. EnvLookup defaults to os.LookupEnv. FileRoot and the Vault fields
// are optional; partially configured vault settings fail construction closed.
type FederationSecretResolverConfig struct {
	EnvLookup             func(string) (string, bool)
	FileRoot              string
	VaultBaseURL          string
	VaultToken            string
	VaultTimeout          time.Duration
	VaultTransport        http.RoundTripper
	VaultMaxResponseBytes int64
}

func newFederationSecretError(message string) error {
	return ceremony.NewFederationError("federation.connection_invalid", message)
}

func validateFederationVaultBaseURL(raw string) (string, error) {
	base := strings.TrimSpace(raw)
	if err := ceremony.ValidateFederationProviderURL(base); err != nil {
		return "", err
	}
	u, err := url.Parse(base)
	if err != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("url is invalid")
	}
	if u.Path != "" {
		for _, segment := range strings.Split(u.Path, "/") {
			if segment == "." || segment == ".." {
				return "", errors.New("url path is invalid")
			}
		}
	}
	return strings.TrimRight(base, "/"), nil
}

func normalizeFederationSecretsDir(raw string) (string, error) {
	root := strings.TrimSpace(raw)
	if root == "" {
		return "", nil
	}
	if strings.ContainsRune(root, 0) {
		return "", errors.New("directory is invalid")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", errors.New("directory is invalid")
	}
	return abs, nil
}

func validateFederationSecretName(name string) error {
	if name == "" || !federationSecretRefNameRegexp.MatchString(name) {
		return errors.New("secret name is invalid")
	}
	if strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") || strings.Contains(name, "//") {
		return errors.New("secret name is invalid")
	}
	for _, segment := range strings.Split(name, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return errors.New("secret name is invalid")
		}
	}
	return nil
}

func normalizeFederationSecretValue(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", newFederationSecretError("identity connection provider secret is unavailable")
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return "", newFederationSecretError("identity connection provider secret is invalid")
		}
	}
	return value, nil
}

func federationSecretContextErr(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	err := ctx.Err()
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return newFederationSecretError("identity connection provider secret request timed out")
	}
	return newFederationSecretError("identity connection provider secret request was canceled")
}

func newFileFederationSecretResolver(root string) ceremony.FederationSecretResolver {
	return func(ctx context.Context, secretRef string) (string, error) {
		if err := federationSecretContextErr(ctx); err != nil {
			return "", err
		}
		name := strings.TrimPrefix(strings.TrimSpace(secretRef), FederationSecretSchemeFile)
		if err := validateFederationSecretName(name); err != nil {
			return "", newFederationSecretError("identity connection file secret reference is invalid")
		}
		rootInfo, err := os.Lstat(root)
		if err != nil || rootInfo.Mode()&os.ModeSymlink != 0 || !rootInfo.IsDir() {
			return "", newFederationSecretError("identity connection file secret backend is unavailable")
		}
		segments := strings.Split(name, "/")
		current := root
		var info os.FileInfo
		for i, segment := range segments {
			current = filepath.Join(current, segment)
			if err := pathWithinFederationSecretRoot(root, current); err != nil {
				return "", err
			}
			info, err = os.Lstat(current)
			if err != nil {
				return "", newFederationSecretError("identity connection provider secret is unavailable")
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return "", newFederationSecretError("identity connection provider secret is invalid")
			}
			if i < len(segments)-1 {
				if !info.IsDir() {
					return "", newFederationSecretError("identity connection provider secret is unavailable")
				}
				continue
			}
		}
		if info == nil || !info.Mode().IsRegular() {
			return "", newFederationSecretError("identity connection provider secret is invalid")
		}
		if info.Size() > MaxFederationSecretFileBytes {
			return "", newFederationSecretError("identity connection provider secret exceeds size limit")
		}
		if info.Mode().Perm()&0o444 == 0 {
			return "", newFederationSecretError("identity connection provider secret is not readable")
		}
		file, err := os.Open(current)
		if err != nil {
			return "", newFederationSecretError("identity connection provider secret is unavailable")
		}
		defer file.Close()
		raw, err := io.ReadAll(io.LimitReader(file, MaxFederationSecretFileBytes+1))
		if err != nil {
			return "", newFederationSecretError("identity connection provider secret is unavailable")
		}
		if len(raw) > MaxFederationSecretFileBytes {
			return "", newFederationSecretError("identity connection provider secret exceeds size limit")
		}
		return normalizeFederationSecretValue(string(raw))
	}
}

func pathWithinFederationSecretRoot(root, candidate string) error {
	rel, err := filepath.Rel(root, candidate)
	if err != nil || rel == "." || rel == ".." ||
		strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return newFederationSecretError("identity connection file secret reference is invalid")
	}
	return nil
}

func newVaultFederationSecretResolver(baseURL, token string, timeout time.Duration, maxBytes int64, transport http.RoundTripper) (ceremony.FederationSecretResolver, error) {
	normalizedBase, err := validateFederationVaultBaseURL(baseURL)
	if err != nil {
		return nil, fmt.Errorf("auth config: %s (%s) is invalid", fileFederationVaultBaseURL, EnvFederationVaultBaseURL)
	}
	if token == "" {
		return nil, fmt.Errorf("auth config: %s (%s) is required when federation vault secret settings are configured", fileFederationVaultToken, EnvFederationVaultToken)
	}
	if invalidTokenChars(token) {
		return nil, fmt.Errorf("auth config: %s (%s) is invalid", fileFederationVaultToken, EnvFederationVaultToken)
	}
	if timeout < 0 || timeout > MaxFederationSecretVaultTimeout {
		return nil, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %s", fileFederationVaultTimeout, EnvFederationVaultTimeout, MaxFederationSecretVaultTimeout)
	}
	if timeout == 0 {
		timeout = DefaultFederationSecretVaultTimeout
	}
	if maxBytes < 0 || maxBytes > MaxFederationSecretVaultMaxResponseBytes {
		return nil, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %d", fileFederationVaultMaxResponseBytes, EnvFederationVaultMaxResponseBytes, MaxFederationSecretVaultMaxResponseBytes)
	}
	if maxBytes == 0 {
		maxBytes = DefaultFederationSecretVaultMaxResponseBytes
	}
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: transport,
	}
	return func(ctx context.Context, secretRef string) (string, error) {
		if err := federationSecretContextErr(ctx); err != nil {
			return "", err
		}
		ref := strings.TrimSpace(secretRef)
		var name string
		switch {
		case strings.HasPrefix(ref, FederationSecretSchemeVault):
			name = strings.TrimPrefix(ref, FederationSecretSchemeVault)
		case strings.HasPrefix(ref, FederationSecretSchemeHTTP):
			name = strings.TrimPrefix(ref, FederationSecretSchemeHTTP)
		default:
			return "", newFederationSecretError("identity connection remote secret reference is invalid")
		}
		if err := validateFederationSecretName(name); err != nil {
			return "", newFederationSecretError("identity connection remote secret reference is invalid")
		}
		if ctx == nil {
			ctx = context.Background()
		}
		target := normalizedBase + federationSecretVaultPath + name
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return "", newFederationSecretError("identity connection provider secret request could not be built")
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", federationSecretVaultUserAgent)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			if federationSecretTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return "", newFederationSecretError("identity connection provider secret request timed out")
			}
			return "", newFederationSecretError("identity connection provider secret backend is unavailable")
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			if resp.StatusCode >= 300 && resp.StatusCode < 400 {
				return "", ceremony.NewFederationError("federation.connection_invalid",
					fmt.Sprintf("identity connection provider secret redirect was rejected (status %d)", resp.StatusCode))
			}
			return "", ceremony.NewFederationError("federation.connection_invalid",
				fmt.Sprintf("identity connection provider secret backend returned status %d", resp.StatusCode))
		}
		raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
		if err != nil {
			if federationSecretTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return "", newFederationSecretError("identity connection provider secret response timed out")
			}
			return "", newFederationSecretError("identity connection provider secret response could not be read")
		}
		if int64(len(raw)) > maxBytes {
			return "", newFederationSecretError("identity connection provider secret response exceeded size limit")
		}
		nameValue, secretValue, err := decodeFederationSecretResponse(raw)
		if err != nil {
			return "", newFederationSecretError("identity connection provider secret response contract failed")
		}
		if strings.TrimSpace(nameValue) != name {
			return "", newFederationSecretError("identity connection provider secret response name does not match reference")
		}
		return normalizeFederationSecretValue(secretValue)
	}, nil
}

func federationSecretTimeout(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	type timeout interface{ Timeout() bool }
	var t timeout
	return errors.As(err, &t) && t.Timeout()
}

func decodeFederationSecretResponse(raw []byte) (string, string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return "", "", errors.New("response must be a single json object")
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	var doc struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	if err := decoder.Decode(&doc); err != nil {
		return "", "", errors.New("response json does not match fixed contract")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return "", "", errors.New("response contains trailing json")
	}
	return doc.Name, doc.Value, nil
}

// NewFederationSecretResolver builds the composite federation secret resolver.
// It performs no network I/O and no filesystem reads; all configuration is
// validated locally and malformed or partial settings fail closed. Unknown or
// unconfigured secret_ref schemes fail closed without falling back to another
// backend.
func NewFederationSecretResolver(cfg FederationSecretResolverConfig) (ceremony.FederationSecretResolver, error) {
	envResolver := ceremony.NewEnvFederationSecretResolver(cfg.EnvLookup)

	fileRoot, err := normalizeFederationSecretsDir(cfg.FileRoot)
	if err != nil {
		return nil, fmt.Errorf("auth config: %s (%s) is invalid", fileFederationSecretsDir, EnvFederationSecretsDir)
	}
	var fileResolver ceremony.FederationSecretResolver
	if fileRoot != "" {
		fileResolver = newFileFederationSecretResolver(fileRoot)
	}

	baseURL := strings.TrimSpace(cfg.VaultBaseURL)
	token := strings.TrimSpace(cfg.VaultToken)
	var vaultResolver ceremony.FederationSecretResolver
	if baseURL != "" || token != "" {
		if baseURL == "" {
			return nil, fmt.Errorf("auth config: %s (%s) is required when federation vault secret settings are configured", fileFederationVaultBaseURL, EnvFederationVaultBaseURL)
		}
		if token == "" {
			return nil, fmt.Errorf("auth config: %s (%s) is required when federation vault secret settings are configured", fileFederationVaultToken, EnvFederationVaultToken)
		}
		vaultResolver, err = newVaultFederationSecretResolver(baseURL, token, cfg.VaultTimeout, cfg.VaultMaxResponseBytes, cfg.VaultTransport)
		if err != nil {
			return nil, err
		}
	}

	return func(ctx context.Context, secretRef string) (string, error) {
		ref := strings.TrimSpace(secretRef)
		if ref == "" {
			return "", newFederationSecretError("identity connection secret reference is empty")
		}
		switch {
		case strings.HasPrefix(ref, FederationSecretSchemeEnv):
			return envResolver(ctx, ref)
		case strings.HasPrefix(ref, FederationSecretSchemeFile):
			if fileResolver == nil {
				return "", newFederationSecretError("identity connection file secret backend is not configured")
			}
			return fileResolver(ctx, ref)
		case strings.HasPrefix(ref, FederationSecretSchemeVault), strings.HasPrefix(ref, FederationSecretSchemeHTTP):
			if vaultResolver == nil {
				return "", newFederationSecretError("identity connection remote secret backend is not configured")
			}
			return vaultResolver(ctx, ref)
		default:
			return "", newFederationSecretError("identity connection secret reference uses an unsupported scheme")
		}
	}, nil
}
