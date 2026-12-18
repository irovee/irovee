package ceremony

// Bounded security fuzz targets for the LDAP/AD strict JSON response parser,
// gateway response contract, and identity/configuration normalization
// parsers. Seed corpora run during normal `go test`.

import (
	"strings"
	"testing"
	"time"
)

func FuzzLDAPDirectoryGatewayResponse(f *testing.F) {
	seeds := []string{
		`{"bind_identity":"alice@example.test","subject":"entry-1","dn":"uid=alice,ou=people,dc=example,dc=test","email":"alice@example.test","email_verified":true,"display_name":"Alice","groups":["cn=eng,ou=groups,dc=example,dc=test"],"account_status":"active"}`,
		`{"bind_identity":"alice@example.test","subject":"entry-1","dn":"uid=alice","email":"alice@example.test","email_verified":true,"account_status":"active"}`,
		`{"bind_identity":"alice@example.test","subject":"entry-1","dn":"uid=alice","email":"alice@example.test","email_verified":true,"account_status":"locked"}`,
		`{"bind_identity":"bob@example.test","subject":"entry-1","dn":"uid=alice","email":"alice@example.test","email_verified":true,"account_status":"active"}`,
		`{"bind_identity":"alice@example.test","bind_identity":"alice@example.test","subject":"s","dn":"d","email":"a@example.test","email_verified":true,"account_status":"active"}`,
		`{"bind_identity":"alice@example.test","subject":"s","dn":"d","email":"a@example.test","email_verified":true,"account_status":"active","unknown":true}`,
		`{"bind_identity":"alice@example.test","subject":"s","dn":"d","email":"a@example.test","email_verified":true,"account_status":"active"} {}`,
		`{}`,
		`[]`,
		`{"bind_identity":`,
		strings.Repeat("[", 64) + strings.Repeat("]", 64),
		`{"bind_identity":"alice@example.test","subject":"s\u0000","dn":"d","email":"a@example.test","email_verified":true,"account_status":"active"}`,
		`{"bind_identity":"alice@example.test","subject":"s","dn":"d","email":"a@example.test","email_verified":"yes","account_status":"active"}`,
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 64<<10 {
			t.Skip()
		}
		now := time.Unix(1700000000, 0).UTC()
		_, _ = decodeLDAPGatewayResponse(raw, "alice@example.test", []string{"cn=eng,ou=groups,dc=example,dc=test"}, now)
	})
}

func FuzzLDAPDirectoryStrictJSONObject(f *testing.F) {
	seeds := []string{
		`{}`, `{"a":1}`, `{"a":1,"a":2}`, `{"a":1} {}`, `null`, `[]`, `"string"`,
		`{"a":{"b":{"c":{"d":{"e":{"f":{"g":{"h":{"i":{"j":{"k":{"l":{"m":{"n":{"o":{"p":{"q":1}}}}}}}}}}}}}}}}`,
		`{"a":"\ud800"}`, `{"a":1,}`, `[1,2,3]`,
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 32<<10 {
			t.Skip()
		}
		var doc ldapGatewayResponseDocument
		_ = decodeLDAPGatewayStrictJSON(raw, &doc)
	})
}

func FuzzLDAPDirectoryIdentityAndConfigParsers(f *testing.F) {
	seeds := []string{
		"", "alice@example.test", " Alice@Example.Test ", " Alice", "Smith, John",
		"*)(uid=*)", `alice\bob`, "alice\x00bob", "alice\r\nbob", "\xff\xfe",
		"ou=people,dc=example,dc=test", "OU=Users, DC=Example, DC=Test",
		"not-a-dn", "ou=people)(uid=*", `ou=bad\zz,dc=test`, "ou= ,dc=test",
		strings.Repeat("a", 600), "ldap", "ad", "saml",
		"#admin", "trail ", "a+b=c", `quote\"semi;`, "lt<gt>", `slash\\value`,
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 4096 {
			t.Skip()
		}
		_, _ = NormalizeLDAPDirectoryBindIdentity(raw)
		_, _ = NormalizeLDAPDirectorySearchBase(raw)
		_, _ = NormalizeLDAPDirectoryProfile(raw)
		_, _ = normalizeLDAPDirectoryEmail(raw)
		_, _ = normalizeLDAPDirectoryGroupAllowlist([]string{raw})
		_ = EscapeLDAPFilterValue(raw)
		_ = EscapeLDAPDNValue(raw)
	})
}
