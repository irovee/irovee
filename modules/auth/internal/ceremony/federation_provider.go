package ceremony

// External identity-provider adapter ports for federation. Discovery, token
// exchange, and userinfo are separate narrow interfaces so callers can wire
// a fixed-shape HTTP client or an in-process test double. No constructor in
// this package performs network I/O.

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

// Exported federation provider bounds/defaults shared with root runtime config
// validation so config load and provider construction cannot drift.
const (
	DefaultFederationProviderTimeout  = defaultFederationProviderTimeout
	DefaultFederationProviderMaxBytes = defaultFederationProviderMaxBytes
	DefaultFederationIDTokenClockSkew = defaultFederationIDTokenClockSkew
	MaxFederationIDTokenClockSkew     = maxFederationIDTokenClockSkew
	DefaultFederationJWKSCacheTTL     = defaultFederationJWKSCacheTTL
	MaxFederationJWKSCacheTTL         = time.Hour
	MaxFederationProviderTimeout      = 2 * time.Minute
	MaxFederationProviderMaxBytes     = 16 << 20
)

// ValidateFederationProviderURL applies the strict federation URL policy:
// https only (loopback http permitted for local testing), absolute host, no
// userinfo, no fragment, and no control/space characters.
func ValidateFederationProviderURL(raw string) error {
	return validateFederationProviderURL(raw)
}

// FederationProviderMetadata is the validated OIDC discovery projection.
type FederationProviderMetadata struct {
	Issuer                string
	AuthorizationEndpoint string
	TokenEndpoint         string
	UserinfoEndpoint      string
	JWKSURI               string
}

// FederationProviderTokenRequest carries the authorization-code exchange
// inputs. Client credentials fall back to HTTP client configuration when
// omitted.
type FederationProviderTokenRequest struct {
	TokenURL     string
	ClientID     string
	ClientSecret string
	Code         string
	RedirectURI  string
	CodeVerifier string
	// ID-token verification expectations. Issuer/JWKSURI fall back to the
	// provider client configuration when omitted; Nonce is required for the
	// federation authorization-code flow.
	Issuer               string
	JWKSURI              string
	Nonce                string
	RequireVerifiedEmail bool
}

// FederationProviderToken is the strict token endpoint response projection.
type FederationProviderToken struct {
	AccessToken   string
	TokenType     string
	ExpiresIn     int
	Scope         string
	IDToken       string
	IDTokenClaims *FederationIDTokenClaims
	RefreshToken  string
}

// FederationProviderUserinfoRequest carries the userinfo request inputs.
type FederationProviderUserinfoRequest struct {
	UserinfoURL string
	AccessToken string
}

// FederationProviderUserinfo is the strict userinfo response projection.
type FederationProviderUserinfo struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
}

// FederationProviderDiscovery resolves provider metadata.
type FederationProviderDiscovery interface {
	Discover(ctx context.Context, metadataURL string) (FederationProviderMetadata, error)
}

// FederationProviderTokenExchange exchanges an authorization code.
type FederationProviderTokenExchange interface {
	ExchangeCode(ctx context.Context, req FederationProviderTokenRequest) (FederationProviderToken, error)
}

// FederationProviderUserinfoClient fetches userinfo claims.
type FederationProviderUserinfoClient interface {
	FetchUserinfo(ctx context.Context, req FederationProviderUserinfoRequest) (FederationProviderUserinfo, error)
}

// FederationProviderPort combines the three provider adapter ports used by
// the federation ceremony.
type FederationProviderPort interface {
	FederationProviderDiscovery
	FederationProviderTokenExchange
	FederationProviderUserinfoClient
}

// FederationSecretResolver resolves a stored secret reference to a secret
// value for identity-connection-owned provider credentials. Nil resolvers
// fail closed.
type FederationSecretResolver func(ctx context.Context, secretRef string) (string, error)

// FederationProviderSettings are the normalized runtime settings for one
// connection's upstream provider. ClientSecret is never returned to callers.
type FederationProviderSettings struct {
	MetadataURL     string
	Issuer          string
	JWKSURI         string
	ClientID        string
	ClientSecret    string
	Scopes          []string
	RedirectOrigins []string
	EmailLinking    string
	JITProvisioning bool
}

// FederationIdentityProviderResolver resolves provider credentials/endpoints
// for a realm-scoped identity_connections row. Nil fails closed.
type FederationIdentityProviderResolver func(ctx context.Context, connection *store.IdentityConnectionRow) (FederationProviderSettings, error)

func normalizeFederationScopes(scopes []string) []string {
	out := make([]string, 0, len(scopes))
	seen := map[string]bool{}
	for _, raw := range scopes {
		for _, item := range strings.Fields(raw) {
			item = strings.TrimSpace(item)
			if item == "" || seen[item] {
				continue
			}
			seen[item] = true
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		out = []string{"openid", "email", "profile"}
	}
	return out
}

var (
	errFederationProviderUnavailable = errors.New("federation provider unavailable")
	errFederationProviderTimeout     = errors.New("federation provider timeout")
)

func federationProviderHTTPError(status int) error {
	if status >= 300 && status < 400 {
		return federationErrf("federation.provider_contract", "federation provider redirect was rejected (status %d)", status)
	}
	return federationErrf("federation.provider_contract", "federation provider returned status %d", status)
}

func isFederationTimeout(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	type timeout interface{ Timeout() bool }
	var t timeout
	if errors.As(err, &t) && t.Timeout() {
		return true
	}
	return false
}

// federationClockNow is a tiny helper used by tests and services.
func federationClockNow(now func() time.Time) time.Time {
	if now != nil {
		return now().UTC()
	}
	return time.Now().UTC()
}

const (
	// FederationSecretRefEnvPrefix is the only supported identity_connections
	// secret_ref format: "env:<ENV_NAME>".
	FederationSecretRefEnvPrefix = "env:"
	// FederationSecretEnvAllowlistPrefix is the required environment variable
	// prefix for identity-connection provider secrets. This prevents a stored
	// secret_ref from reading arbitrary process environment variables.
	FederationSecretEnvAllowlistPrefix = "IROVEE_FEDERATION_SECRET_"
)

var federationSecretEnvNamePattern = regexp.MustCompile(`^IROVEE_FEDERATION_SECRET_[A-Z0-9_]+$`)

// NewEnvFederationSecretResolver resolves identity-connection secret_ref values
// strictly from environment variables matching the allowlisted
// IROVEE_FEDERATION_SECRET_* namespace. Secret values are never logged or
// included in errors; missing, malformed, or disallowed references fail
// closed.
func NewEnvFederationSecretResolver(lookup func(string) (string, bool)) FederationSecretResolver {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	return func(_ context.Context, secretRef string) (string, error) {
		ref := strings.TrimSpace(secretRef)
		if ref == "" {
			return "", federationErr("federation.connection_invalid", "identity connection secret reference is empty")
		}
		if !strings.HasPrefix(ref, FederationSecretRefEnvPrefix) {
			return "", federationErr("federation.connection_invalid", "identity connection secret reference must use env: with an allowlisted variable name")
		}
		name := strings.TrimPrefix(ref, FederationSecretRefEnvPrefix)
		if len(name) > 160 || !federationSecretEnvNamePattern.MatchString(name) {
			return "", federationErr("federation.connection_invalid", "identity connection secret reference is not allowlisted")
		}
		raw, ok := lookup(name)
		if !ok {
			return "", federationErr("federation.connection_invalid", "identity connection provider secret is unavailable")
		}
		value := strings.TrimSpace(raw)
		if value == "" {
			return "", federationErr("federation.connection_invalid", "identity connection provider secret is unavailable")
		}
		for _, r := range value {
			if r < 0x20 || r == 0x7f {
				return "", federationErr("federation.connection_invalid", "identity connection provider secret is invalid")
			}
		}
		return value, nil
	}
}

// IdentityConnectionProviderResolverConfig configures the repository-backed
// default resolver for identity_connections rows.
//
// identity_connections stores only the issuer, opaque secret_ref, and a
// reference to the platform client row (not the upstream provider client id).
// Upstream provider defaults therefore come from deployment configuration;
// per-connection provider secrets come from allowlisted environment variables
// referenced by secret_ref.
type IdentityConnectionProviderResolverConfig struct {
	MetadataURL     string
	JWKSURI         string
	ClientID        string
	ClientSecret    string
	Scopes          []string
	EmailLinking    string
	JITProvisioning bool
	SecretResolver  FederationSecretResolver
}

// NewIdentityConnectionProviderResolver builds the default resolver used for
// stored identity_connections rows. Construction validates configured defaults
// and performs no network or database I/O. The resolved settings never expose
// the client secret to callers beyond the ceremony-internal settings struct.
func NewIdentityConnectionProviderResolver(cfg IdentityConnectionProviderResolverConfig) (FederationIdentityProviderResolver, error) {
	metadataURL := strings.TrimSpace(cfg.MetadataURL)
	if metadataURL != "" {
		if err := validateFederationProviderURL(metadataURL); err != nil {
			return nil, federationErrCause("federation.misconfigured", "identity connection provider metadata URL is invalid", err)
		}
	}
	jwksURI := strings.TrimSpace(cfg.JWKSURI)
	if jwksURI != "" {
		if err := validateFederationProviderURL(jwksURI); err != nil {
			return nil, federationErrCause("federation.misconfigured", "identity connection provider jwks URL is invalid", err)
		}
	}
	clientID := strings.TrimSpace(cfg.ClientID)
	clientSecret := strings.TrimSpace(cfg.ClientSecret)
	for _, candidate := range []struct {
		name  string
		value string
	}{{"client_id", clientID}, {"client_secret", clientSecret}} {
		for _, r := range candidate.value {
			if r < 0x20 || r == 0x7f {
				return nil, federationErr("federation.misconfigured", "identity connection provider "+candidate.name+" is invalid")
			}
		}
	}
	if clientSecret != "" && clientID == "" {
		return nil, federationErr("federation.misconfigured", "identity connection provider client_id is required when a default client_secret is configured")
	}
	emailLinking := strings.ToLower(strings.TrimSpace(cfg.EmailLinking))
	if emailLinking == "" {
		emailLinking = "verified_existing_user_only"
	}
	if emailLinking != "verified_existing_user_only" && emailLinking != "disabled" {
		return nil, federationErr("federation.misconfigured", "identity connection provider email_linking must be verified_existing_user_only or disabled")
	}
	scopes := normalizeFederationScopes(cfg.Scopes)
	secretResolver := cfg.SecretResolver
	return func(ctx context.Context, row *store.IdentityConnectionRow) (FederationProviderSettings, error) {
		if row == nil {
			return FederationProviderSettings{}, federationErr("federation.connection_not_found", "identity connection was not found")
		}
		if protocol := strings.ToLower(strings.TrimSpace(row.Protocol)); protocol != "oidc" {
			return FederationProviderSettings{}, federationErr("federation.unsupported_protocol", "identity connection protocol is not supported by the federation ceremony")
		}
		issuer := strings.TrimRight(strings.TrimSpace(row.Issuer), "/")
		if issuer == "" {
			return FederationProviderSettings{}, federationErr("federation.connection_invalid", "identity connection issuer is not configured")
		}
		if err := validateFederationProviderURL(issuer); err != nil {
			return FederationProviderSettings{}, federationErrCause("federation.connection_invalid", "identity connection issuer is invalid", err)
		}
		effectiveMetadataURL := metadataURL
		if effectiveMetadataURL == "" {
			effectiveMetadataURL = issuer + "/.well-known/openid-configuration"
		}
		if err := validateFederationProviderURL(effectiveMetadataURL); err != nil {
			return FederationProviderSettings{}, federationErrCause("federation.connection_invalid", "identity connection provider metadata URL is invalid", err)
		}
		if clientID == "" {
			return FederationProviderSettings{}, federationErr("federation.connection_invalid", "identity connection provider client_id is not configured")
		}
		resolvedSecret := clientSecret
		secretRef := strings.TrimSpace(row.SecretRef)
		if secretRef != "" {
			if secretResolver == nil {
				return FederationProviderSettings{}, federationErr("federation.connection_invalid", "identity connection secret resolver is not configured")
			}
			secret, err := secretResolver(ctx, secretRef)
			if err != nil {
				if FederationErrorCode(err) != "" {
					return FederationProviderSettings{}, err
				}
				return FederationProviderSettings{}, federationErrCause("federation.connection_invalid", "identity connection provider secret is unavailable", err)
			}
			resolvedSecret = strings.TrimSpace(secret)
		}
		if resolvedSecret == "" {
			return FederationProviderSettings{}, federationErr("federation.connection_invalid", "identity connection provider client_secret is not configured")
		}
		settings := FederationProviderSettings{
			MetadataURL:     effectiveMetadataURL,
			Issuer:          issuer,
			JWKSURI:         jwksURI,
			ClientID:        clientID,
			ClientSecret:    resolvedSecret,
			Scopes:          append([]string(nil), scopes...),
			EmailLinking:    emailLinking,
			JITProvisioning: cfg.JITProvisioning,
		}
		return normalizeFederationProviderSettings(settings)
	}, nil
}
