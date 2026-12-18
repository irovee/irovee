package api

import (
	"testing"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

// Bounded seed corpus only: the decoder rejects deeply nested/oversized
// documents with stable SCIM errors and must never panic.
func FuzzSCIMStrictJSONDecoder(f *testing.F) {
	seeds := []string{
		`{"schemas":["urn:ietf:params:scim:schemas:core:2.0:User"],"userName":"alice@example.test","active":true}`,
		`{"schemas":["urn:ietf:params:scim:schemas:core:2.0:User"],"userName":"a","emails":[{"value":"a@example.test","primary":true}]}`,
		`{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"replace","path":"active","value":false}]}`,
		`{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"remove","path":"members[value eq \"0198f1a4-7c0e-7c01-8c01-8c018c018c01\"]"}]}`,
		`{"schemas":["urn:ietf:params:scim:schemas:core:2.0:Group"],"displayName":"engineering","members":[{"value":"0198f1a4-7c0e-7c01-8c01-8c018c018c01"}]}`,
		`{"schemas":["x"],"userName":"a","userName":"b"}`,
		`{"a":{"b":{"c":{"d":{"e":{"f":{"g":{"h":{"i":1}}}}}}}}}`,
		`{"userName":"a"} trailing`,
		`null`,
		`[1,2,3]`,
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if err := scimValidateStrictJSON(data); err != nil && ceremony.SCIMErrorCode(err) == "" {
			t.Fatalf("strict json error without scim code: %v", err)
		}
		_, _ = scimDecodeUserCreate(data)
		_, _ = scimDecodeUserReplace(data)
		_, _ = scimDecodeUserPatch(data)
		_, _ = scimDecodeGroupCreate(data)
		_, _ = scimDecodeGroupReplace(data)
		_, _ = scimDecodeGroupPatch(data)
		_, _ = scimParseIfMatch(string(data))
	})
}
