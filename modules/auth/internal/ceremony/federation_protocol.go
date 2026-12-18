package ceremony

import "strings"

// Federation protocol adapter seam accepted by
// decisions/auth/2026-12-18-federation-protocol-adapters.md.
//
// This file defines protocol kinds and the narrow adapter identity contract
// shared by SAML 2.0 Web SSO, LDAP/AD directory authentication, and SCIM 2.0
// provisioning adapters. Implementations stay fail-closed until a protocol is
// explicitly enabled for a connection and configured by deployment allowlist.

type FederationProtocolKind string

const (
	FederationProtocolOIDC FederationProtocolKind = "oidc"
	FederationProtocolSAML FederationProtocolKind = "saml"
	FederationProtocolLDAP FederationProtocolKind = "ldap"
	FederationProtocolAD   FederationProtocolKind = "ad"
	FederationProtocolSCIM FederationProtocolKind = "scim"
)

// ParseFederationProtocolKind normalizes and validates a configured protocol
// identifier. Unknown or malformed kinds return false (fail closed).
func ParseFederationProtocolKind(raw string) (FederationProtocolKind, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "oidc", "oauth2":
		return FederationProtocolOIDC, true
	case "saml", "saml2":
		return FederationProtocolSAML, true
	case "ldap":
		return FederationProtocolLDAP, true
	case "ad":
		return FederationProtocolAD, true
	case "scim", "scim2":
		return FederationProtocolSCIM, true
	default:
		return "", false
	}
}

// IsHumanLoginProtocol reports whether the protocol participates in human
// federation login (sessions are always issued via the existing ceremony
// session helper). SCIM is provisioning-only and never a login protocol.
func (k FederationProtocolKind) IsHumanLoginProtocol() bool {
	switch k {
	case FederationProtocolOIDC, FederationProtocolSAML, FederationProtocolLDAP, FederationProtocolAD:
		return true
	default:
		return false
	}
}

// IsProvisioningProtocol reports whether the protocol is inbound provisioning
// only (no human authentication, session, or token issuance).
func (k FederationProtocolKind) IsProvisioningProtocol() bool {
	return k == FederationProtocolSCIM
}

// FederationProtocolAdapter is the identity contract implemented by each
// protocol adapter. Scope, validation, linking, and audit semantics are
// governed by the accepted Auth contract and ADR.
type FederationProtocolAdapter interface {
	Protocol() FederationProtocolKind
}
