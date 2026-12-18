// Genesis platform-admin bootstrap entry for pilot binaries.
// Both serve entrypoints (irovee/app/cmd/serve and
// irovee-ee/app/cmd/ee) call MaybeBootstrapAdmin after migrations
// and before serving. It lives here (not in app code) because only
// the auth module tree may import its internal ceremony package.
//
// Contract (fail-closed):
//   - IROVEE_BOOTSTRAP_ADMIN_EMAIL, IROVEE_BOOTSTRAP_ADMIN_PASSWORD,
//     and IROVEE_BOOTSTRAP_PEPPER must be set together or not at all;
//     any subset is a startup error, never a default.
//   - On an auth schema with zero accounts, creates the genesis admin
//     through the login ceremonies (same tables/hash profile as the
//     login path) and logs the account + realm IDs (never the password).
//   - On a schema that already has accounts, does nothing (logs skip).
package auth

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	iconfig "github.com/irovee/irovee/app/config"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

// RuntimeAuthConfig is the resolved ceremony/WebAuthn/CORS configuration
// for the auth module's wave-2/3/5 HTTP routes.
type RuntimeAuthConfig struct {
	Ceremony ceremony.Config
	WebAuthn ceremony.WebAuthnConfig
	Issuer   string
	// CORSOrigins is the exact-match static allowlist for the Routes()
	// CORS middleware. Defaults to the configured WebAuthn RP origins when
	// auth_cors_origins/IROVEE_AUTH_CORS_ORIGINS is unset; wildcards are
	// rejected by the CORS policy (never widened).
	CORSOrigins []string
	// Wave-5 provider and partner-participant configuration. Every group is
	// optional; absent config leaves the corresponding adapter nil and
	// dependent operations fail closed. Partially specified or malformed
	// config fails closed at load.
	BrandingAssets       RuntimeBrandingAssetStoreConfig
	BrandingDNS          RuntimeBrandingDNSConfig
	BrandingPublisher    RuntimeBrandingPublisherConfig
	TenantDomainRegistry RuntimeTenantDomainRegistryConfig
	PartnerParticipants  RuntimePartnerParticipantsConfig
	// Notifier is the production notification gateway configuration for
	// email-verification, password-reset, and mobile-OTP delivery. Complete
	// absence keeps the no-op route defaults; any configured key requires a
	// complete SMTP + webhook gateway and malformed/partial config fails load.
	Notifier RuntimeNotifierConfig
	// Federation resolves optional provider-client and identity-connection
	// resolver defaults. Complete absence leaves MountFederation on its
	// previous default provider/fail-closed identity-connection behavior;
	// partial or malformed configuration fails load closed.
	Federation RuntimeFederationConfig
	// FederationProtocols resolves optional SAML/LDAP/SCIM protocol enable
	// flags, connection allowlists, SAML SP defaults, and LDAP gateway
	// configuration. All protocols are disabled by default; partial or
	// malformed configuration fails load closed.
	FederationProtocols RuntimeFederationProtocolConfig
}

// LoadRuntimeAuthConfig resolves auth runtime configuration env-over-file
// through irovee/app/config (see package note). Missing secrets or
// relying-party settings are not boot errors: the routes still mount and
// the dependent handlers fail closed with explicit configuration errors.
// Malformed configured values (bad duration/integer) fail closed at load.
func LoadRuntimeAuthConfig() (RuntimeAuthConfig, error) {
	file, err := iconfig.Load(iconfig.Path())
	if err != nil {
		return RuntimeAuthConfig{}, fmt.Errorf("auth config: %w", err)
	}
	return RuntimeAuthConfigFrom(file)
}

// RuntimeAuthConfigFrom resolves auth runtime configuration from a parsed
// config file; explicitly set environment variables still win.
func RuntimeAuthConfigFrom(file map[string]string) (RuntimeAuthConfig, error) {
	pepper := iconfig.Str(file, "IROVEE_AUTH_PEPPER", "auth_pepper", "")
	if pepper == "" {
		pepper = iconfig.Str(file, "IROVEE_BOOTSTRAP_PEPPER", "auth_pepper", "")
	}
	tokenSecret := iconfig.Str(file, "IROVEE_AUTH_TOKEN_SECRET", "auth_token_secret", "")
	authCodeTTL, err := durationSetting("auth_code_ttl", iconfig.Str(file, "IROVEE_AUTH_CODE_TTL", "auth_code_ttl", ""))
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	deviceTTL, err := durationSetting("device_code_ttl", iconfig.Str(file, "IROVEE_DEVICE_CODE_TTL", "device_code_ttl", ""))
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	deviceInterval, err := durationSetting("device_poll_interval", iconfig.Str(file, "IROVEE_DEVICE_POLL_INTERVAL", "device_poll_interval", ""))
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	csrfTTL, err := durationSetting("csrf_ttl", iconfig.Str(file, "IROVEE_CSRF_TTL", "csrf_ttl", ""))
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	webauthnTTL, err := durationSetting("webauthn_challenge_ttl", iconfig.Str(file, "IROVEE_WEBAUTHN_CHALLENGE_TTL", "webauthn_challenge_ttl", ""))
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	webauthnTimeoutMs, err := intSetting("webauthn_timeout_ms", iconfig.Str(file, "IROVEE_WEBAUTHN_TIMEOUT_MS", "webauthn_timeout_ms", ""))
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	originsRaw := iconfig.Str(file, "IROVEE_WEBAUTHN_ORIGINS", "webauthn_origins", "")
	origins := parseOriginList(originsRaw)
	corsOrigins := parseOriginList(iconfig.Str(file, "IROVEE_AUTH_CORS_ORIGINS", "auth_cors_origins", ""))
	if len(corsOrigins) == 0 {
		corsOrigins = append([]string(nil), origins...)
	}
	providerCfg, err := loadRuntimeProviderConfig(file)
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	notifierCfg, err := loadRuntimeNotifierConfig(file)
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	federationCfg, err := RuntimeFederationConfigFrom(file)
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	protocolCfg, err := RuntimeFederationProtocolConfigFrom(file)
	if err != nil {
		return RuntimeAuthConfig{}, err
	}
	cfg := RuntimeAuthConfig{
		Ceremony: ceremony.Config{
			PasswordPepper: pepper,
			TokenSecret:    tokenSecret,
			AuthCodeTTL:    authCodeTTL,
			DeviceTTL:      deviceTTL,
			DeviceInterval: deviceInterval,
			CSRFTTL:        csrfTTL,
		},
		WebAuthn: ceremony.WebAuthnConfig{
			RPID:          iconfig.Str(file, "IROVEE_WEBAUTHN_RP_ID", "webauthn_rp_id", ""),
			RPDisplayName: iconfig.Str(file, "IROVEE_WEBAUTHN_RP_NAME", "webauthn_rp_name", ""),
			RPOrigins:     origins,
			TTL:           webauthnTTL,
			TimeoutMs:     webauthnTimeoutMs,
		},
		Issuer:               strings.TrimRight(strings.TrimSpace(iconfig.Str(file, "IROVEE_AUTH_ISSUER", "auth_issuer", "")), "/"),
		CORSOrigins:          corsOrigins,
		BrandingAssets:       providerCfg.BrandingAssets,
		BrandingDNS:          providerCfg.BrandingDNS,
		BrandingPublisher:    providerCfg.BrandingPublisher,
		TenantDomainRegistry: providerCfg.TenantDomainRegistry,
		PartnerParticipants:  providerCfg.PartnerParticipants,
		Notifier:             notifierCfg,
		Federation:           federationCfg,
		FederationProtocols:  protocolCfg,
	}
	// Validate adapter configuration now (constructors perform no network
	// I/O) so partially specified or malformed provider settings fail boot.
	if _, err := BuildWave5MountOptions(cfg); err != nil {
		return RuntimeAuthConfig{}, fmt.Errorf("auth config: %w", err)
	}
	return cfg, nil
}

func parseOriginList(raw string) []string {
	origins := make([]string, 0, 1)
	for _, part := range strings.Split(raw, ",") {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}

func durationSetting(key, raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("auth config: %s must be a non-negative duration (got %q)", key, raw)
	}
	return d, nil
}

func intSetting(key, raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("auth config: %s must be a non-negative integer (got %q)", key, raw)
	}
	return n, nil
}

// MaybeBootstrapAdmin provisions the genesis admin iff the bootstrap
// trio is fully set. Values resolve environment-over-file (see
// irovee/app/config): explicit env vars win; irovee.conf fills the
// rest. See package note.
func MaybeBootstrapAdmin(ctx context.Context, pool *pgxpool.Pool) error {
	file, err := iconfig.Load(iconfig.Path())
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	email := iconfig.Str(file, "IROVEE_BOOTSTRAP_ADMIN_EMAIL", "admin_email", "")
	password := iconfig.Str(file, "IROVEE_BOOTSTRAP_ADMIN_PASSWORD", "admin_password", "")
	pepper := iconfig.Str(file, "IROVEE_BOOTSTRAP_PEPPER", "auth_pepper", "")
	set := email != "" || password != "" || pepper != ""
	if !set {
		return nil
	}
	if email == "" || password == "" || pepper == "" {
		return fmt.Errorf("bootstrap: IROVEE_BOOTSTRAP_ADMIN_EMAIL, IROVEE_BOOTSTRAP_ADMIN_PASSWORD, and IROVEE_BOOTSTRAP_PEPPER must be set together")
	}
	acct, realm, created, err := ceremony.BootstrapAdmin(ctx, pool,
		ceremony.Config{PasswordPepper: pepper}, email, password, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	if !created {
		log.Print("bootstrap: accounts exist, skipping genesis admin")
		return nil
	}
	log.Printf("bootstrap: genesis platform admin created account=%s realm=%s email=%s", acct, realm, email)
	return nil
}
