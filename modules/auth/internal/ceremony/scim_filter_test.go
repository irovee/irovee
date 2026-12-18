package ceremony_test

import (
	"strings"
	"testing"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func TestSCIMFilterParserAllowlistEscapingAndInjectionRejection(t *testing.T) {
	parsed, err := ceremony.ParseSCIMFilter(`userName eq "alice@example.test"`, "user", 512)
	if err != nil || parsed.Attribute != "userName" || parsed.Value != "alice@example.test" {
		t.Fatalf("simple filter parsed=%+v err=%v", parsed, err)
	}
	// Escaped quote and backslash become literal value bytes, never syntax.
	parsed, err = ceremony.ParseSCIMFilter(`externalId eq "a\"b\\c"`, "user", 512)
	if err != nil || parsed.Attribute != "externalId" || parsed.Value != `a"b\c` {
		t.Fatalf("escaped filter parsed=%+v err=%v", parsed, err)
	}
	// Bounded conjunction.
	parsed, err = ceremony.ParseSCIMFilter(`userName eq "alice" and active eq true and externalId eq "ext"`, "user", 512)
	if err != nil || len(parsed.And) != 3 {
		t.Fatalf("and filter parsed=%+v err=%v", parsed, err)
	}
	// Too many clauses fail closed.
	if _, err := ceremony.ParseSCIMFilter(`userName eq "a" and userName eq "b" and userName eq "c" and userName eq "d" and userName eq "e"`, "user", 512); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidFilter {
		t.Fatalf("clause bound err=%v", err)
	}
	// Group rejects user-only attributes.
	if _, err := ceremony.ParseSCIMFilter(`userName eq "a"`, "group", 512); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidFilter {
		t.Fatalf("group userName err=%v", err)
	}
	for _, bad := range []string{
		``,
		`userName eq "x" or userName eq "y"`,
		`userName eq "x" and`,
		`userName ne "x"`,
		`userName co "x"`,
		`userName eq "unterminated`,
		`userName eq "bad\nescape"`,
		"userName eq \"control\x01char\"",
		`userName eq "x"; DROP TABLE auth.accounts`,
		`id eq "not-a-uuid"`,
		`active eq "maybe"`,
		`userName eq "` + strings.Repeat("a", 600) + `"`,
	} {
		if _, err := ceremony.ParseSCIMFilter(bad, "user", 512); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidFilter {
			t.Fatalf("bad filter %q err=%v code=%s", bad, err, ceremony.SCIMErrorCode(err))
		}
	}
	if _, err := ceremony.ParseSCIMFilter(`userName eq "`+strings.Repeat("a", 600)+`"`, "user", 1024); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidFilter {
		t.Fatalf("oversized value err=%v", err)
	}
	if _, err := ceremony.ParseSCIMFilter(`userName eq "a"`, "unknown", 512); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidFilter {
		t.Fatalf("unknown resource type err=%v", err)
	}
}

func FuzzSCIMFilterParser(f *testing.F) {
	seeds := []string{
		`userName eq "alice@example.test"`,
		`externalId eq "ext\"one"`,
		`displayName eq "Engineering" and id eq "0198f1a4-7c0e-7c01-8c01-8c018c018c01"`,
		`userName eq "x" or 1=1`,
		`members[value eq "0198f1a4-7c0e-7c01-8c01-8c018c018c01"]`,
		strings.Repeat("a", 1024),
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		for _, kind := range []string{"user", "group"} {
			parsed, err := ceremony.ParseSCIMFilter(input, kind, 512)
			if err != nil {
				if ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidFilter {
					t.Fatalf("filter error missing scim code: %v", err)
				}
				continue
			}
			if len(parsed.And) == 0 && strings.TrimSpace(parsed.Attribute) == "" {
				t.Fatalf("successful filter missing attribute: %+v", parsed)
			}
			if len(parsed.And) > 4 {
				t.Fatalf("filter clause bound exceeded: %d", len(parsed.And))
			}
		}
	})
}
