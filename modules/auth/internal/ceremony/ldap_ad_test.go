package ceremony_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

func TestLDAPDirectoryADProfileMappingAndDirectAdapterFailClosed(t *testing.T) {
	// Existing provider-connection strategy mapping keeps AD under the LDAP kind.
	providerCfg, canonical, err := ceremony.ParseProviderConnectionConfig("ad", `{"host":"dc.example.test","port":636,"base_dn":"dc=example,dc=test","use_tls":true}`)
	if err != nil {
		t.Fatalf("parse ad provider config: %v", err)
	}
	if providerCfg.Strategy != "ad" || providerCfg.Kind != "ldap" || providerCfg.LDAP == nil ||
		providerCfg.LDAP.Host != "dc.example.test" || providerCfg.LDAP.Port != 636 ||
		providerCfg.LDAP.BaseDN != "dc=example,dc=test" || !providerCfg.LDAP.UseTLS || canonical == "" {
		t.Fatalf("ad provider config = %+v canonical=%q", providerCfg, canonical)
	}

	// Direct LDAP/AD adapter is disabled by default and fails closed even when
	// explicitly enabled until a vetted dependency/deployment approval exists.
	if _, err := ceremony.NewLDAPDirectoryDirectAdapter(ceremony.LDAPDirectAdapterConfig{}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("disabled direct adapter err = %v", err)
	}
	if _, err := ceremony.NewLDAPDirectoryDirectAdapter(ceremony.LDAPDirectAdapterConfig{
		Enabled: true, Profile: ceremony.LDAPDirectoryProfileAD, Host: "dc.example.test", Port: 636,
		BaseDN: "dc=example,dc=test", UseTLS: true,
	}); ceremony.FederationErrorCode(err) != "federation.unsupported_protocol" {
		t.Fatalf("enabled direct adapter err = %v", err)
	}
	var zeroDirect ceremony.LDAPDirectoryDirectAdapter
	if _, err := zeroDirect.Authenticate(context.Background(), ceremony.LDAPDirectoryAuthenticationRequest{}); ceremony.FederationErrorCode(err) != "federation.unsupported_protocol" {
		t.Fatalf("zero direct adapter authenticate err = %v", err)
	}

	// Direct adapter port fails closed through the ceremony when stubbed.
	f := seedFederationFixture(t)
	actor := f.identityActor()
	conn := ldapTestCreateConnection(t, f, actor, "ldap-ad-direct", "https://ldap-ad-direct.example.test", "ad-direct.example.test", "", fedClient)
	resolver := func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		return ldapTestConnectionConfig(conn.ID), nil
	}
	svc := ldapTestNewAuthService(t, f, &zeroDirect, resolver, []string{conn.ID}, []string{fedApp}, 2*time.Second)
	if _, err := svc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "ad-direct.example.test", "alice@example.test", "direct-P@ssw0rd")); ceremony.FederationErrorCode(err) != "federation.unsupported_protocol" {
		t.Fatalf("stubbed direct port err = %v", err)
	}
}

func TestLDAPDirectoryADGatewayProfileMapping(t *testing.T) {
	f := seedFederationFixture(t)
	response := ldapTestGatewayResponseBody(t,
		"alice", "ad-object-guid-1", "CN=Alice,OU=Users,DC=corp,DC=example,DC=test",
		"link@example.test", true, "Alice AD", nil, "active")
	g := newLDAPTestGateway(t, func(req ldapTestGatewayRequest) (int, string) {
		if req.BindIdentity == "alice@example.test" {
			return http.StatusOK, ldapTestGatewayResponseBody(t,
				"alice@example.test", "ad-object-guid-upn", "CN=Alice,OU=Users,DC=corp,DC=example,DC=test",
				"unknown@example.test", true, "Alice UPN", nil, "active")
		}
		return http.StatusOK, response
	})
	client := ldapTestNewGatewayClient(t, g.URL(), 2*time.Second, nil)
	actor := f.identityActor()
	conn := ldapTestCreateConnection(t, f, actor, "ldap-ad-profile", "https://ldap-ad-profile.example.test", "example.test", "", fedClient)
	adConfig := func() ceremony.LDAPDirectoryConnectionConfig {
		return ceremony.LDAPDirectoryConnectionConfig{
			ConnectionID:     conn.ID,
			Profile:          ceremony.LDAPDirectoryProfileAD,
			SearchBase:       "OU=Users,DC=corp,DC=example,DC=test",
			FilterKey:        "sAMAccountName",
			StableIdentifier: "objectGUID",
			Attributes: []string{
				"dn", "objectGUID", "userPrincipalName", "sAMAccountName",
				"mail", "displayName", "memberOf", "userAccountControl", "mail",
			},
			GroupAllowlist:  []string{"CN=Engineering,OU=Groups,DC=corp,DC=example,DC=test"},
			EmailLinking:    "verified_existing_user_only",
			RedirectOrigins: []string{"https://app.example.test"},
		}
	}
	cfg := adConfig()
	resolver := func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		return cfg, nil
	}
	svc := ldapTestNewAuthService(t, f, client, resolver, []string{conn.ID}, []string{fedApp}, 2*time.Second)
	params := ldapTestAuthParams(conn.ID, "example.test", "Alice", "ad-P@ssw0rd")
	result, err := svc.Authenticate(f.ctx, params)
	if err != nil {
		t.Fatalf("ad authenticate: %v", err)
	}
	if result.AccountID != fedAccount || !result.Linked || result.ContextType != "tenant" ||
		len(result.AuthMethods) != 2 || result.AuthMethods[0] != "federation" || result.AuthMethods[1] != "ad" {
		t.Fatalf("ad result = %+v", result)
	}
	last := g.LastRequest()
	if last.Profile != "ad" || last.FilterKey != "sAMAccountName" ||
		last.StableIdentifier != "objectGUID" ||
		last.SearchBase != "OU=Users,DC=corp,DC=example,DC=test" {
		t.Fatalf("ad gateway request = %+v", last)
	}
	if len(last.Attributes) != 8 {
		t.Fatalf("ad attributes not deduplicated/bounded: %v", last.Attributes)
	}
	for _, attr := range []string{"objectGUID", "userPrincipalName", "sAMAccountName"} {
		found := false
		for _, got := range last.Attributes {
			if got == attr {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("ad attribute %q missing from %v", attr, last.Attributes)
		}
	}

	// Invalid AD/ldap profile mappings fail closed before adapter call.
	invalidCases := []struct {
		name   string
		mutate func(*ceremony.LDAPDirectoryConnectionConfig)
	}{
		{"ad filter uid", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.FilterKey = "uid" }},
		{"ad stable entryUUID", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.StableIdentifier = "entryUUID" }},
		{"ad attribute entryUUID", func(c *ceremony.LDAPDirectoryConnectionConfig) { c.Attributes = []string{"objectGUID", "entryUUID"} }},
		{"ldap attribute objectGUID", func(c *ceremony.LDAPDirectoryConnectionConfig) {
			c.Profile = ceremony.LDAPDirectoryProfileLDAP
			c.FilterKey = "uid"
			c.StableIdentifier = "entryUUID"
			c.Attributes = []string{"objectGUID"}
		}},
	}
	callsBefore := g.Calls()
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			bad := adConfig()
			tc.mutate(&bad)
			badResolver := func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
				return bad, nil
			}
			badSvc := ldapTestNewAuthService(t, f, client, badResolver, []string{conn.ID}, []string{fedApp}, 2*time.Second)
			if _, err := badSvc.Authenticate(f.ctx, params); ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
				t.Fatalf("err = %v", err)
			}
			if g.Calls() != callsBefore {
				t.Fatalf("invalid AD mapping reached gateway")
			}
		})
	}

	// UPN/sAMAccountName mapping is accepted only as explicit configured profile fields.
	upnCfg := adConfig()
	upnCfg.FilterKey = "userPrincipalName"
	upnCfg.StableIdentifier = "userPrincipalName"
	upnResolver := func(context.Context, *store.IdentityConnectionRow) (ceremony.LDAPDirectoryConnectionConfig, error) {
		return upnCfg, nil
	}
	upnSvc := ldapTestNewAuthService(t, f, client, upnResolver, []string{conn.ID}, []string{fedApp}, 2*time.Second)
	if _, err := upnSvc.Authenticate(f.ctx, ldapTestAuthParams(conn.ID, "example.test", "alice@example.test", "ad-P@ssw0rd")); ceremony.FederationErrorCode(err) != "federation.account_not_linked" {
		t.Fatalf("configured UPN mapping err = %v", err)
	}
	if g.LastRequest().FilterKey != "userPrincipalName" || g.LastRequest().StableIdentifier != "userPrincipalName" {
		t.Fatalf("configured UPN mapping gateway request = %+v", g.LastRequest())
	}
}

func TestLDAPDirectoryProfileNormalizationAndEscaping(t *testing.T) {
	for raw, want := range map[string]ceremony.LDAPDirectoryProfile{
		"": ceremony.LDAPDirectoryProfileLDAP, "ldap": ceremony.LDAPDirectoryProfileLDAP,
		"LDAP": ceremony.LDAPDirectoryProfileLDAP, "ad": ceremony.LDAPDirectoryProfileAD,
		" AD ": ceremony.LDAPDirectoryProfileAD,
	} {
		got, err := ceremony.NormalizeLDAPDirectoryProfile(raw)
		if err != nil || got != want {
			t.Fatalf("profile %q = %q err=%v want %q", raw, got, err, want)
		}
	}
	if _, err := ceremony.NormalizeLDAPDirectoryProfile("saml"); ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
		t.Fatalf("unknown profile err = %v", err)
	}
	for raw, want := range map[string]string{
		" Alice@Example.Test ": "alice@example.test",
		"uid=alice,ou=people":  "uid=alice,ou=people",
	} {
		got, err := ceremony.NormalizeLDAPDirectoryBindIdentity(raw)
		if err != nil || got != want {
			t.Fatalf("identity %q = %q err=%v want %q", raw, got, err, want)
		}
	}
	invalidIdentities := []string{
		"", "   ", "*)(uid=*)", "alice(bob)", `alice\bob`, "alice\x00bob",
		"alice\nbob", strings.Repeat("a", ceremony.LDAPDirectoryMaxIdentityLength+1),
		"\xff\xfe",
	}
	for _, raw := range invalidIdentities {
		if _, err := ceremony.NormalizeLDAPDirectoryBindIdentity(raw); ceremony.FederationErrorCode(err) != "federation.directory_identity_invalid" {
			t.Fatalf("invalid identity %q err = %v", raw, err)
		}
	}
	if got, err := ceremony.NormalizeLDAPDirectorySearchBase(" OU=Users, DC=Example, DC=Test "); err != nil || got != "OU=Users, DC=Example, DC=Test" {
		t.Fatalf("search base = %q err=%v", got, err)
	}
	invalidSearchBases := []string{
		"", "not-a-dn", "ou=people)(uid=*", "ou=,dc=test", "ou=people,",
		`ou=bad\zz,dc=test`, "dc=test,ou=bad=value", strings.Repeat("dc=a,", 400) + "dc=test",
	}
	for _, raw := range invalidSearchBases {
		if _, err := ceremony.NormalizeLDAPDirectorySearchBase(raw); ceremony.FederationErrorCode(err) != "federation.connection_invalid" {
			t.Fatalf("invalid search base %q err = %v", raw, err)
		}
	}
	if got := ceremony.EscapeLDAPFilterValue("a*b(c)\\d\x00\x01"); got != `a\2ab\28c\29\5cd\00\01` {
		t.Fatalf("filter escape = %q", got)
	}
	dnCases := map[string]string{
		" Smith":       `\ Smith`,
		"Smith, John":  `Smith\, John`,
		"a+b=c":        `a\+b\=c`,
		"#admin":       `\#admin`,
		"trail ":       `trail\ `,
		"quote\"semi;": `quote\"semi\;`,
		"lt<gt>":       `lt\<gt\>`,
		"slash\\value": `slash\\value`,
		"\x00\x01":     `\00\01`,
		"":             "",
	}
	for raw, want := range dnCases {
		if got := ceremony.EscapeLDAPDNValue(raw); got != want {
			t.Fatalf("dn escape %q = %q want %q", raw, got, want)
		}
	}
	// Seeded malformed parser inputs never panic.
	for _, seed := range []string{"", "{", "null", "[]", "\x00", strings.Repeat("(", 32), "ou=people,dc=example,dc=test"} {
		_, _ = ceremony.NormalizeLDAPDirectoryBindIdentity(seed)
		_, _ = ceremony.NormalizeLDAPDirectorySearchBase(seed)
		_ = ceremony.EscapeLDAPFilterValue(seed)
		_ = ceremony.EscapeLDAPDNValue(seed)
	}
}
