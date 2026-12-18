package ceremony

// External identity-provider adapter ports for federation. Discovery, token
// exchange, and userinfo are separate narrow interfaces so callers can wire
// a fixed-shape HTTP client or an in-process test double. No constructor in
// this package performs network I/O.

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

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
