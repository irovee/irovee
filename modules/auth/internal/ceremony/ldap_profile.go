package ceremony

// LDAP/AD directory authentication profile helpers.
//
// AD is an explicit profile of the LDAP directory adapter (never a second
// protocol path). Profile configuration is strict and allowlisted: search
// base, fixed filter key, stable identifier mapping, returned attributes, and
// group allowlist all fail closed when absent or unknown. Identity inputs are
// normalized and bounded; filter/DN escape helpers are provided for direct
// directory use, while the gateway protocol never accepts an arbitrary filter.

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/irovee/irovee/modules/auth/store"
)

// LDAPDirectoryProfile selects the explicit directory profile on the LDAP
// adapter.
type LDAPDirectoryProfile string

const (
	LDAPDirectoryProfileLDAP LDAPDirectoryProfile = "ldap"
	LDAPDirectoryProfileAD   LDAPDirectoryProfile = "ad"
)

const (
	LDAPDirectoryMaxIdentityLength      = 512
	LDAPDirectoryMaxPasswordLength      = 4096
	LDAPDirectoryMaxSearchBaseLength    = 1024
	LDAPDirectoryMaxSubjectLength       = 512
	LDAPDirectoryMaxDNLength            = 1024
	LDAPDirectoryMaxEmailLength         = 320
	LDAPDirectoryMaxDisplayNameLength   = 512
	LDAPDirectoryMaxGroupValueLength    = 256
	LDAPDirectoryMaxGroups              = 64
	LDAPDirectoryMaxAttributes          = 16
	LDAPDirectoryMaxGroupAllowlistItems = 64
)

var (
	ldapProfileFilterKeys = map[LDAPDirectoryProfile][]string{
		LDAPDirectoryProfileLDAP: {"uid", "cn", "mail"},
		LDAPDirectoryProfileAD:   {"userPrincipalName", "sAMAccountName", "mail"},
	}
	ldapProfileStableIdentifiers = map[LDAPDirectoryProfile][]string{
		LDAPDirectoryProfileLDAP: {"entryUUID", "dn", "uid", "mail"},
		LDAPDirectoryProfileAD:   {"objectGUID", "dn", "userPrincipalName", "sAMAccountName"},
	}
	ldapProfileAttributes = map[LDAPDirectoryProfile][]string{
		LDAPDirectoryProfileLDAP: {"dn", "entryUUID", "uid", "cn", "mail", "displayName", "memberOf"},
		LDAPDirectoryProfileAD:   {"dn", "objectGUID", "userPrincipalName", "sAMAccountName", "mail", "displayName", "memberOf", "userAccountControl"},
	}
	ldapAttributeTypePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]{0,63}$`)
)

// NormalizeLDAPDirectoryProfile normalizes and strictly validates a profile.
func NormalizeLDAPDirectoryProfile(raw string) (LDAPDirectoryProfile, error) {
	profile := LDAPDirectoryProfile(strings.ToLower(strings.TrimSpace(raw)))
	switch profile {
	case "", LDAPDirectoryProfileLDAP:
		return LDAPDirectoryProfileLDAP, nil
	case LDAPDirectoryProfileAD:
		return LDAPDirectoryProfileAD, nil
	default:
		return "", federationErr("federation.connection_invalid", "ldap directory profile is not supported")
	}
}

func ldapAllowlistedValue(raw string, allowed []string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	lower := strings.ToLower(trimmed)
	for _, item := range allowed {
		if strings.ToLower(item) == lower {
			return item, true
		}
	}
	return "", false
}

func ldapValidIdentifierString(raw string, maxLen int) bool {
	if raw == "" || len(raw) > maxLen || !utf8.ValidString(raw) {
		return false
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// NormalizeLDAPDirectoryBindIdentity trims, lowercases, and validates a
// directory bind identity. Control characters, filter metacharacters, and
// overlong values fail closed so client input can never alter a fixed filter
// template.
func NormalizeLDAPDirectoryBindIdentity(raw string) (string, error) {
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "", federationErr("federation.directory_identity_invalid", "directory identity is invalid")
		}
	}
	value := strings.TrimSpace(raw)
	if !ldapValidIdentifierString(value, LDAPDirectoryMaxIdentityLength) {
		return "", federationErr("federation.directory_identity_invalid", "directory identity is invalid")
	}
	if strings.ContainsAny(value, "*()\\") {
		return "", federationErr("federation.directory_identity_invalid", "directory identity is invalid")
	}
	return strings.ToLower(value), nil
}

func normalizeLDAPDirectoryEmail(raw string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if !ldapValidIdentifierString(value, LDAPDirectoryMaxEmailLength) {
		return "", errors.New("directory email is invalid")
	}
	if strings.ContainsAny(value, " \t") || strings.Count(value, "@") != 1 {
		return "", errors.New("directory email is invalid")
	}
	at := strings.IndexByte(value, '@')
	if at <= 0 || at >= len(value)-1 {
		return "", errors.New("directory email is invalid")
	}
	return value, nil
}

func validateLDAPDNValue(raw string) error {
	if raw == "" {
		return errors.New("dn value is empty")
	}
	if strings.HasPrefix(raw, " ") || strings.HasSuffix(raw, " ") {
		return errors.New("dn value has unescaped boundary space")
	}
	for i := 0; i < len(raw); {
		b := raw[i]
		if b == '\\' {
			if i+1 >= len(raw) {
				return errors.New("dn value escape is malformed")
			}
			next := raw[i+1]
			if i+2 < len(raw) && isHexByte(next) && isHexByte(raw[i+2]) {
				i += 3
				continue
			}
			if strings.ContainsRune(`,+"\\<>;= #`, rune(next)) {
				i += 2
				continue
			}
			return errors.New("dn value escape is unsupported")
		}
		if b < 0x20 || b == 0x7f {
			return errors.New("dn value contains control characters")
		}
		if strings.ContainsRune("()*,\"<>;=+", rune(b)) {
			return errors.New("dn value contains unescaped special characters")
		}
		if b < 0x80 {
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(raw[i:])
		if r == utf8.RuneError && size == 1 {
			return errors.New("dn value is not valid utf-8")
		}
		i += size
	}
	return nil
}

func isHexByte(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

// NormalizeLDAPDirectorySearchBase validates and canonicalizes a search base
// DN. It rejects filter metacharacters and malformed DN syntax so a configured
// base can never inject an arbitrary LDAP filter.
func NormalizeLDAPDirectorySearchBase(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if !ldapValidIdentifierString(value, LDAPDirectoryMaxSearchBaseLength) {
		return "", federationErr("federation.connection_invalid", "ldap search_base is invalid")
	}
	if strings.ContainsAny(value, "()*") {
		return "", federationErr("federation.connection_invalid", "ldap search_base is invalid")
	}
	// Split into RDNs on unescaped commas.
	parts := make([]string, 0, 4)
	start := 0
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' {
			i++
			continue
		}
		if value[i] == ',' {
			parts = append(parts, strings.TrimSpace(value[start:i]))
			start = i + 1
		}
	}
	parts = append(parts, strings.TrimSpace(value[start:]))
	if len(parts) == 0 {
		return "", federationErr("federation.connection_invalid", "ldap search_base is invalid")
	}
	for _, rdn := range parts {
		if rdn == "" {
			return "", federationErr("federation.connection_invalid", "ldap search_base is invalid")
		}
		eq := -1
		for i := 0; i < len(rdn); i++ {
			if rdn[i] == '\\' {
				i++
				continue
			}
			if rdn[i] == '=' {
				eq = i
				break
			}
		}
		if eq <= 0 || eq >= len(rdn)-1 {
			return "", federationErr("federation.connection_invalid", "ldap search_base is invalid")
		}
		attr := strings.TrimSpace(rdn[:eq])
		if !ldapAttributeTypePattern.MatchString(attr) {
			return "", federationErr("federation.connection_invalid", "ldap search_base is invalid")
		}
		if err := validateLDAPDNValue(rdn[eq+1:]); err != nil {
			return "", federationErr("federation.connection_invalid", "ldap search_base is invalid")
		}
	}
	return value, nil
}

func normalizeLDAPDirectoryQueryOptions(profile LDAPDirectoryProfile, filterKey, stableIdentifier string, attributes []string) (string, string, []string, error) {
	filterAllowed, ok := ldapProfileFilterKeys[profile]
	if !ok {
		return "", "", nil, federationErr("federation.connection_invalid", "ldap directory profile is not supported")
	}
	filterKey, ok = ldapAllowlistedValue(filterKey, filterAllowed)
	if !ok {
		return "", "", nil, federationErr("federation.connection_invalid", "ldap filter_key is not allowlisted for this profile")
	}
	stableAllowed, ok := ldapProfileStableIdentifiers[profile]
	if !ok {
		return "", "", nil, federationErr("federation.connection_invalid", "ldap directory profile is not supported")
	}
	stableIdentifier, ok = ldapAllowlistedValue(stableIdentifier, stableAllowed)
	if !ok {
		return "", "", nil, federationErr("federation.connection_invalid", "ldap stable_identifier is not allowlisted for this profile")
	}
	attrAllowed, ok := ldapProfileAttributes[profile]
	if !ok {
		return "", "", nil, federationErr("federation.connection_invalid", "ldap directory profile is not supported")
	}
	if len(attributes) == 0 {
		return "", "", nil, federationErr("federation.connection_invalid", "ldap attributes allowlist is required")
	}
	if len(attributes) > LDAPDirectoryMaxAttributes {
		return "", "", nil, federationErr("federation.connection_invalid", "ldap attributes allowlist exceeds bound")
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(attributes))
	for _, raw := range attributes {
		canonical, ok := ldapAllowlistedValue(raw, attrAllowed)
		if !ok {
			return "", "", nil, federationErr("federation.connection_invalid", "ldap attribute is not allowlisted for this profile")
		}
		key := strings.ToLower(canonical)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, canonical)
	}
	return filterKey, stableIdentifier, out, nil
}

func normalizeLDAPDirectoryGroupAllowlist(raw []string) ([]string, error) {
	if len(raw) > LDAPDirectoryMaxGroupAllowlistItems {
		return nil, federationErr("federation.connection_invalid", "ldap group allowlist exceeds bound")
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		value := strings.TrimSpace(item)
		if !ldapValidIdentifierString(value, LDAPDirectoryMaxGroupValueLength) {
			return nil, federationErr("federation.connection_invalid", "ldap group allowlist value is invalid")
		}
		if seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out, nil
}

func filterLDAPDirectoryGroups(raw []string, allowlist []string) ([]string, error) {
	if len(raw) > LDAPDirectoryMaxGroups {
		return nil, federationErr("federation.provider_contract", "directory identity response contains too many groups")
	}
	if len(allowlist) == 0 {
		// Validate oversized/malformed groups even when none are mapped.
		for _, item := range raw {
			if !ldapValidIdentifierString(strings.TrimSpace(item), LDAPDirectoryMaxGroupValueLength) {
				return nil, federationErr("federation.provider_contract", "directory identity response group is invalid")
			}
		}
		return []string{}, nil
	}
	allowed := make(map[string]bool, len(allowlist))
	for _, item := range allowlist {
		allowed[item] = true
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		value := strings.TrimSpace(item)
		if !ldapValidIdentifierString(value, LDAPDirectoryMaxGroupValueLength) {
			return nil, federationErr("federation.provider_contract", "directory identity response group is invalid")
		}
		if !allowed[value] || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out, nil
}

// LDAPDirectoryConnectionConfig is the strict per-connection directory
// configuration returned by a deployment-owned resolver for an active
// canonical identity_connections row. Construction performs no I/O.
type LDAPDirectoryConnectionConfig struct {
	ConnectionID     string
	Profile          LDAPDirectoryProfile
	SearchBase       string
	FilterKey        string
	StableIdentifier string
	Attributes       []string
	GroupAllowlist   []string
	EmailLinking     string
	JITProvisioning  bool
	RedirectOrigins  []string
}

func normalizeLDAPDirectoryConnectionConfig(in LDAPDirectoryConnectionConfig, row *store.IdentityConnectionRow) (LDAPDirectoryConnectionConfig, error) {
	out := in
	if row == nil {
		return out, federationErr("federation.connection_not_found", "identity connection was not found")
	}
	connectionID := strings.TrimSpace(in.ConnectionID)
	if connectionID != "" && connectionID != row.ID {
		return out, federationErr("federation.connection_scope_denied", "directory configuration does not match identity connection")
	}
	out.ConnectionID = row.ID
	profile, err := NormalizeLDAPDirectoryProfile(string(in.Profile))
	if err != nil {
		return out, err
	}
	out.Profile = profile
	searchBase, err := NormalizeLDAPDirectorySearchBase(in.SearchBase)
	if err != nil {
		return out, err
	}
	out.SearchBase = searchBase
	filterKey, stableIdentifier, attributes, err := normalizeLDAPDirectoryQueryOptions(profile, in.FilterKey, in.StableIdentifier, in.Attributes)
	if err != nil {
		return out, err
	}
	out.FilterKey = filterKey
	out.StableIdentifier = stableIdentifier
	out.Attributes = attributes
	groups, err := normalizeLDAPDirectoryGroupAllowlist(in.GroupAllowlist)
	if err != nil {
		return out, err
	}
	out.GroupAllowlist = groups
	out.EmailLinking = strings.ToLower(strings.TrimSpace(in.EmailLinking))
	if out.EmailLinking == "" {
		out.EmailLinking = "verified_existing_user_only"
	}
	if out.EmailLinking != "verified_existing_user_only" && out.EmailLinking != "disabled" {
		return out, federationErr("federation.connection_invalid", "email_linking must be verified_existing_user_only or disabled")
	}
	if len(in.RedirectOrigins) > 0 {
		origins, originErr := normalizeRedirectOrigins(in.RedirectOrigins)
		if originErr != nil {
			return out, federationErr("federation.connection_invalid", "directory redirect_origins are invalid")
		}
		out.RedirectOrigins = origins
	} else {
		out.RedirectOrigins = nil
	}
	return out, nil
}

// EscapeLDAPFilterValue escapes a value for safe inclusion in an LDAP search
// filter assertion per RFC 4515. Arbitrary filters are never built from client
// input; fixed templates and this escaper protect configured lookups.
func EscapeLDAPFilterValue(value string) string {
	var b strings.Builder
	const hex = "0123456789abcdef"
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch c {
		case 0:
			b.WriteString(`\00`)
		case '*':
			b.WriteString(`\2a`)
		case '(':
			b.WriteString(`\28`)
		case ')':
			b.WriteString(`\29`)
		case '\\':
			b.WriteString(`\5c`)
		default:
			if c < 0x20 || c == 0x7f {
				b.WriteByte('\\')
				b.WriteByte(hex[c>>4])
				b.WriteByte(hex[c&0x0f])
			} else {
				b.WriteByte(c)
			}
		}
	}
	return b.String()
}

// EscapeLDAPDNValue escapes a value for safe inclusion as an LDAP DN
// attribute value per RFC 4514.
func EscapeLDAPDNValue(value string) string {
	if value == "" {
		return ""
	}
	const hex = "0123456789abcdef"
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		special := strings.IndexByte(`,+"\\<>;=`, c) >= 0
		edge := (i == 0 && (c == ' ' || c == '#')) || (i == len(value)-1 && c == ' ')
		if c == 0 || c < 0x20 || c == 0x7f {
			b.WriteByte('\\')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0f])
			continue
		}
		if special || edge {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}
