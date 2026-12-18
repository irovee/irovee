package ceremony

// Optional direct LDAP/LDAPS directory bind adapter.
//
// Gateway-first is mandatory: direct directory binds expose credential and
// TLS/search risk and are disabled by default. No vetted pure-Go LDAP client
// dependency is currently part of the Auth module's approved dependency set,
// and the repository forbids unsafe/cgo shortcuts for this surface. Per the
// accepted ADR (decisions/auth/2026-12-18-federation-protocol-adapters.md)
// this constructor therefore fails closed until an owning security review
// approves adding a vetted pure-Go LDAP client (for example
// github.com/go-ldap/ldap/v3), with mandatory LDAPS/StartTLS certificate and
// hostname verification, referral rejection/allowlisting, bounded search
// paging/timeouts/response attributes, read-only operations only, bind secret
// resolution through the allowlisted secret resolver, no password logging,
// and explicit AD profile mapping (objectGUID stable identifier; UPN and
// sAMAccountName only when configured).
//
// The port request/result types are shared with the gateway adapter so a
// future approved direct implementation plugs in without weakening the
// gateway path or the ceremony's linking/session rules.

import (
	"context"
	"time"
)

// LDAPDirectAdapterConfig is the strict configuration shape a future vetted
// direct LDAP/LDAPS adapter would require. It is intentionally not wired to a
// network implementation.
type LDAPDirectAdapterConfig struct {
	Enabled          bool
	Profile          LDAPDirectoryProfile
	Host             string
	Port             int
	BaseDN           string
	BindDN           string
	BindSecretRef    string
	UseTLS           bool
	StartTLS         bool
	Timeout          time.Duration
	MaxResponseBytes int64
	FilterKey        string
	StableIdentifier string
	Attributes       []string
	GroupAllowlist   []string
	SecretResolver   FederationSecretResolver
}

// LDAPDirectoryDirectAdapter is a fail-closed direct adapter placeholder.
type LDAPDirectoryDirectAdapter struct{}

var _ LDAPDirectoryAuthenticator = (*LDAPDirectoryDirectAdapter)(nil)

// NewLDAPDirectoryDirectAdapter fails closed for both disabled and enabled
// configurations. Direct LDAP/AD bind requires a vetted client dependency and
// deployment/security approval before implementation may be enabled.
func NewLDAPDirectoryDirectAdapter(cfg LDAPDirectAdapterConfig) (*LDAPDirectoryDirectAdapter, error) {
	if !cfg.Enabled {
		return nil, federationErr("federation.misconfigured", "direct ldap directory adapter is disabled")
	}
	return nil, federationErr("federation.unsupported_protocol", "direct ldap directory bind requires a vetted pure-Go LDAP client dependency and deployment approval; use the ldap directory gateway adapter")
}

// Authenticate always fails closed; direct binds must not be reachable through
// an accidentally constructed zero value.
func (a *LDAPDirectoryDirectAdapter) Authenticate(_ context.Context, _ LDAPDirectoryAuthenticationRequest) (LDAPDirectoryAuthenticationResult, error) {
	return LDAPDirectoryAuthenticationResult{}, federationErr("federation.unsupported_protocol", "direct ldap directory bind is not available; use the ldap directory gateway adapter")
}
