package api

// Strict fixed-shape SCIM 2.0 JSON request decoding.
//
// The decoder rejects invalid UTF-8, duplicate object keys at every nesting
// level, excessive nesting/node counts, trailing JSON, unknown or wrongly
// cased fields, unsupported schemas, oversized field values, and dangerous
// object keys. No flexible field guessing or alternate-shape decoding exists.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	scimUserSchema     = "urn:ietf:params:scim:schemas:core:2.0:User"
	scimGroupSchema    = "urn:ietf:params:scim:schemas:core:2.0:Group"
	scimPatchOpSchema  = "urn:ietf:params:scim:api:messages:2.0:PatchOp"
	scimListSchema     = "urn:ietf:params:scim:api:messages:2.0:ListResponse"
	scimErrorSchema    = "urn:ietf:params:scim:api:messages:2.0:Error"
	scimJSONMaxDepth   = 8
	scimJSONMaxNodes   = 10000
	scimJSONMaxString  = 8192
	scimJSONHardMaxLen = 1 << 20
)

func scimDecodeError(code string, status int, scimType, message string) error {
	return &ceremony.SCIMError{Code: code, Message: message, Status: status, SCIMType: scimType}
}

func scimInvalidValue(message string) error {
	return scimDecodeError(ceremony.SCIMCodeInvalidValue, 400, "invalidValue", message)
}

func scimInvalidSyntax(message string) error {
	return scimDecodeError(ceremony.SCIMCodeInvalidRequest, 400, "invalidSyntax", message)
}

func scimInvalidPath(message string) error {
	return scimDecodeError(ceremony.SCIMCodeInvalidPath, 400, "invalidPath", message)
}

// scimValidateStrictJSON validates one complete strict JSON document: valid
// UTF-8, no duplicate keys at any depth, bounded depth/node/string sizes, no
// dangerous object keys, and no trailing tokens.
func scimValidateStrictJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return scimInvalidSyntax("request body is required")
	}
	if len(trimmed) > scimJSONHardMaxLen {
		return scimDecodeError(ceremony.SCIMCodePayloadTooLarge, 413, "", "scim request body is too large")
	}
	if !utf8.Valid(trimmed) {
		return scimInvalidSyntax("request body is not valid utf-8 json")
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	nodes := 0
	if err := scimValidateJSONValue(dec, 0, &nodes); err != nil {
		return err
	}
	if tok, err := dec.Token(); err != io.EOF {
		_ = tok
		if err == nil {
			return scimInvalidSyntax("request body contains trailing json")
		}
		return scimInvalidSyntax("request body contains trailing json")
	}
	return nil
}

func scimValidateJSONValue(dec *json.Decoder, depth int, nodes *int) error {
	if depth > scimJSONMaxDepth {
		return scimInvalidSyntax("json nesting exceeds maximum depth")
	}
	*nodes++
	if *nodes > scimJSONMaxNodes {
		return scimInvalidSyntax("json document exceeds maximum complexity")
	}
	tok, err := dec.Token()
	if err != nil {
		return scimInvalidSyntax("request body is not valid json")
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		if s, isString := tok.(string); isString {
			if len(s) > scimJSONMaxString {
				return scimInvalidSyntax("json string exceeds maximum length")
			}
		}
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return scimInvalidSyntax("request body is not valid json")
			}
			key, ok := keyTok.(string)
			if !ok {
				return scimInvalidSyntax("json object key is invalid")
			}
			if len(key) == 0 || len(key) > 128 || scimHasControlRune(key) {
				return scimInvalidSyntax("json object key is invalid")
			}
			lowerKey := strings.ToLower(key)
			switch lowerKey {
			case "__proto__", "constructor", "prototype":
				return scimInvalidSyntax("json object key is not accepted")
			}
			if seen[key] {
				return scimInvalidSyntax("json object contains duplicate keys")
			}
			seen[key] = true
			if err := scimValidateJSONValue(dec, depth+1, nodes); err != nil {
				return err
			}
		}
		endTok, err := dec.Token()
		if err != nil {
			return scimInvalidSyntax("request body is not valid json")
		}
		if endDelim, ok := endTok.(json.Delim); !ok || endDelim != '}' {
			return scimInvalidSyntax("request body is not valid json")
		}
		return nil
	case '[':
		for dec.More() {
			if err := scimValidateJSONValue(dec, depth+1, nodes); err != nil {
				return err
			}
		}
		endTok, err := dec.Token()
		if err != nil {
			return scimInvalidSyntax("request body is not valid json")
		}
		if endDelim, ok := endTok.(json.Delim); !ok || endDelim != ']' {
			return scimInvalidSyntax("request body is not valid json")
		}
		return nil
	default:
		return scimInvalidSyntax("request body is not valid json")
	}
}

func scimHasControlRune(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func scimStrictUnmarshal(raw []byte, dst any) error {
	if err := scimValidateStrictJSON(raw); err != nil {
		return err
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return scimInvalidSyntax("request body does not match the expected schema")
	}
	return nil
}

func scimObject(raw []byte, field string, allowed map[string]bool) (map[string]json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, scimInvalidValue(field + " must be a json object")
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &obj); err != nil || obj == nil {
		return nil, scimInvalidValue(field + " must be a json object")
	}
	for key := range obj {
		if !allowed[key] {
			return nil, scimInvalidValue("field " + field + "." + key + " is not supported")
		}
	}
	return obj, nil
}

func scimArray(raw []byte, field string, maxItems int) ([]json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, scimInvalidValue(field + " must be an array")
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, scimInvalidValue(field + " must be an array")
	}
	if len(items) > maxItems {
		return nil, scimInvalidValue(field + " exceeds maximum item count")
	}
	return items, nil
}

func scimIsJSONNull(raw []byte) bool {
	return string(bytes.TrimSpace(raw)) == "null"
}

func scimString(raw []byte, field string, maxLen int, required bool) (string, error) {
	if scimIsJSONNull(raw) {
		if required {
			return "", scimInvalidValue(field + " is required")
		}
		return "", nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", scimInvalidValue(field + " must be a string")
	}
	if len(value) > maxLen {
		return "", scimInvalidValue(field + " exceeds maximum length")
	}
	if scimHasControlRune(value) {
		return "", scimInvalidValue(field + " contains control characters")
	}
	if required && strings.TrimSpace(value) == "" {
		return "", scimInvalidValue(field + " is required")
	}
	return value, nil
}

func scimBool(raw []byte, field string) (bool, error) {
	if scimIsJSONNull(raw) {
		return false, scimInvalidValue(field + " must be a boolean")
	}
	var value bool
	if err := json.Unmarshal(raw, &value); err != nil {
		return false, scimInvalidValue(field + " must be a boolean")
	}
	return value, nil
}

func scimSchemas(raw []byte, expected string) error {
	items, err := scimArray(raw, "schemas", 4)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return scimInvalidValue("schemas is required")
	}
	seen := map[string]bool{}
	for i, item := range items {
		value, err := scimString(item, fmt.Sprintf("schemas[%d]", i), 256, true)
		if err != nil {
			return err
		}
		if value != expected {
			return scimDecodeError(ceremony.SCIMCodeUnsupported, 400, "invalidSyntax", "unsupported scim schema")
		}
		if seen[value] {
			return scimInvalidValue("schemas contains duplicate entries")
		}
		seen[value] = true
	}
	if !seen[expected] {
		return scimDecodeError(ceremony.SCIMCodeUnsupported, 400, "invalidSyntax", "required scim schema is missing")
	}
	return nil
}

func scimDecodeName(raw []byte) (givenName, familyName string, err error) {
	obj, err := scimObject(raw, "name", map[string]bool{
		"formatted": true, "givenName": true, "familyName": true,
	})
	if err != nil {
		return "", "", err
	}
	if v, ok := obj["formatted"]; ok {
		if _, err := scimString(v, "name.formatted", 512, false); err != nil {
			return "", "", err
		}
	}
	if v, ok := obj["givenName"]; ok {
		givenName, err = scimString(v, "name.givenName", 255, false)
		if err != nil {
			return "", "", err
		}
	}
	if v, ok := obj["familyName"]; ok {
		familyName, err = scimString(v, "name.familyName", 255, false)
		if err != nil {
			return "", "", err
		}
	}
	return givenName, familyName, nil
}

func scimDecodeEmails(raw []byte) ([]ceremony.SCIMEmail, error) {
	items, err := scimArray(raw, "emails", 10)
	if err != nil {
		return nil, err
	}
	out := make([]ceremony.SCIMEmail, 0, len(items))
	for i, item := range items {
		prefix := fmt.Sprintf("emails[%d]", i)
		obj, err := scimObject(item, prefix, map[string]bool{
			"value": true, "primary": true, "type": true, "display": true,
		})
		if err != nil {
			return nil, err
		}
		valueRaw, ok := obj["value"]
		if !ok {
			return nil, scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(valueRaw, prefix+".value", 512, true)
		if err != nil {
			return nil, err
		}
		email := ceremony.SCIMEmail{Value: value}
		if v, ok := obj["primary"]; ok {
			email.Primary, err = scimBool(v, prefix+".primary")
			if err != nil {
				return nil, err
			}
		}
		if v, ok := obj["type"]; ok {
			email.Type, err = scimString(v, prefix+".type", 64, false)
			if err != nil {
				return nil, err
			}
		}
		if v, ok := obj["display"]; ok {
			email.Display, err = scimString(v, prefix+".display", 512, false)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, email)
	}
	return out, nil
}

type scimDecodedUserRequest struct {
	ID    string
	Input ceremony.SCIMUserCreateInput
}

func scimDecodeUserRequest(raw []byte, create bool) (*scimDecodedUserRequest, error) {
	if err := scimValidateStrictJSON(raw); err != nil {
		return nil, err
	}
	obj, err := scimObject(raw, "user", map[string]bool{
		"schemas": true, "id": true, "externalId": true, "userName": true,
		"name": true, "displayName": true, "emails": true, "active": true,
		"meta": true,
	})
	if err != nil {
		return nil, err
	}
	schemasRaw, ok := obj["schemas"]
	if !ok {
		return nil, scimInvalidValue("schemas is required")
	}
	if err := scimSchemas(schemasRaw, scimUserSchema); err != nil {
		return nil, err
	}
	out := &scimDecodedUserRequest{}
	if v, ok := obj["id"]; ok {
		id, err := scimString(v, "id", 64, false)
		if err != nil {
			return nil, err
		}
		if create && strings.TrimSpace(id) != "" {
			return nil, scimDecodeError(ceremony.SCIMCodeInvalidRequest, 400, "mutability", "id is read-only on create")
		}
		out.ID = strings.TrimSpace(id)
	}
	if v, ok := obj["externalId"]; ok {
		out.Input.ExternalID, err = scimString(v, "externalId", 512, false)
		if err != nil {
			return nil, err
		}
	}
	userNameRaw, ok := obj["userName"]
	if !ok {
		return nil, scimInvalidValue("userName is required")
	}
	out.Input.UserName, err = scimString(userNameRaw, "userName", 512, true)
	if err != nil {
		return nil, err
	}
	if v, ok := obj["name"]; ok && !scimIsJSONNull(v) {
		out.Input.GivenName, out.Input.FamilyName, err = scimDecodeName(v)
		if err != nil {
			return nil, err
		}
	}
	if v, ok := obj["displayName"]; ok {
		out.Input.DisplayName, err = scimString(v, "displayName", 512, false)
		if err != nil {
			return nil, err
		}
	}
	if v, ok := obj["emails"]; ok && !scimIsJSONNull(v) {
		out.Input.Emails, err = scimDecodeEmails(v)
		if err != nil {
			return nil, err
		}
	}
	if v, ok := obj["active"]; ok && !scimIsJSONNull(v) {
		active, err := scimBool(v, "active")
		if err != nil {
			return nil, err
		}
		out.Input.Active = &active
	}
	if v, ok := obj["meta"]; ok && !scimIsJSONNull(v) {
		if _, err := scimObject(v, "meta", map[string]bool{
			"resourceType": true, "version": true, "created": true,
			"lastModified": true, "location": true,
		}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func scimDecodeUserCreate(raw []byte) (*ceremony.SCIMUserCreateInput, error) {
	decoded, err := scimDecodeUserRequest(raw, true)
	if err != nil {
		return nil, err
	}
	return &decoded.Input, nil
}

func scimDecodeUserReplace(raw []byte) (*scimDecodedUserRequest, error) {
	return scimDecodeUserRequest(raw, false)
}

// scimDecodePatchOperations validates the PatchOp envelope and returns raw
// operation objects.
func scimDecodePatchOperations(raw []byte) ([]map[string]json.RawMessage, error) {
	if err := scimValidateStrictJSON(raw); err != nil {
		return nil, err
	}
	obj, err := scimObject(raw, "patch", map[string]bool{"schemas": true, "Operations": true})
	if err != nil {
		return nil, err
	}
	schemasRaw, ok := obj["schemas"]
	if !ok {
		return nil, scimInvalidValue("schemas is required")
	}
	if err := scimSchemas(schemasRaw, scimPatchOpSchema); err != nil {
		return nil, err
	}
	opsRaw, ok := obj["Operations"]
	if !ok {
		return nil, scimInvalidValue("Operations is required")
	}
	items, err := scimArray(opsRaw, "Operations", 50)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, scimInvalidValue("Operations must not be empty")
	}
	out := make([]map[string]json.RawMessage, 0, len(items))
	for i, item := range items {
		opObj, err := scimObject(item, fmt.Sprintf("Operations[%d]", i), map[string]bool{
			"op": true, "path": true, "value": true,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, opObj)
	}
	return out, nil
}

type scimPatchOp struct {
	Op     string
	Path   string
	Value  json.RawMessage
	HasVal bool
}

func scimDecodeOperation(opObj map[string]json.RawMessage, index int) (*scimPatchOp, error) {
	prefix := fmt.Sprintf("Operations[%d]", index)
	opRaw, ok := opObj["op"]
	if !ok {
		return nil, scimInvalidValue(prefix + ".op is required")
	}
	op, err := scimString(opRaw, prefix+".op", 16, true)
	if err != nil {
		return nil, err
	}
	op = strings.ToLower(strings.TrimSpace(op))
	switch op {
	case "add", "replace", "remove":
	default:
		return nil, scimInvalidValue(prefix + ".op is not supported")
	}
	out := &scimPatchOp{Op: op, Value: opObj["value"]}
	if v, ok := opObj["path"]; ok {
		path, err := scimString(v, prefix+".path", 256, false)
		if err != nil {
			return nil, err
		}
		out.Path = strings.TrimSpace(path)
	}
	if _, ok := opObj["value"]; ok {
		out.HasVal = true
	}
	return out, nil
}

func scimDecodeUserPatch(raw []byte) (ceremony.SCIMUserPatch, error) {
	ops, err := scimDecodePatchOperations(raw)
	if err != nil {
		return ceremony.SCIMUserPatch{}, err
	}
	patch := ceremony.SCIMUserPatch{}
	for i, opObj := range ops {
		op, err := scimDecodeOperation(opObj, i)
		if err != nil {
			return patch, err
		}
		if err := scimApplyUserPatchOp(&patch, op, i); err != nil {
			return patch, err
		}
	}
	return patch, nil
}

func scimApplyUserPatchOp(patch *ceremony.SCIMUserPatch, op *scimPatchOp, index int) error {
	prefix := fmt.Sprintf("Operations[%d]", index)
	if op.Path == "" {
		if op.Op == "remove" || !op.HasVal || scimIsJSONNull(op.Value) {
			return scimInvalidValue(prefix + " requires path or object value")
		}
		obj, err := scimObject(op.Value, prefix+".value", map[string]bool{
			"active": true, "userName": true, "externalId": true,
			"displayName": true, "givenName": true, "familyName": true,
			"name": true, "emails": true,
		})
		if err != nil {
			return err
		}
		for key, rawVal := range obj {
			switch key {
			case "active":
				value, err := scimBool(rawVal, "value.active")
				if err != nil {
					return err
				}
				active := value
				patch.SetActive = &active
			case "userName":
				value, err := scimString(rawVal, "value.userName", 512, true)
				if err != nil {
					return err
				}
				v := value
				patch.SetUserName = &v
			case "externalId":
				value, err := scimString(rawVal, "value.externalId", 512, false)
				if err != nil {
					return err
				}
				v := value
				patch.SetExternalID = &v
			case "displayName":
				value, err := scimString(rawVal, "value.displayName", 512, false)
				if err != nil {
					return err
				}
				v := value
				patch.SetDisplayName = &v
			case "givenName":
				value, err := scimString(rawVal, "value.givenName", 255, false)
				if err != nil {
					return err
				}
				v := value
				patch.SetGivenName = &v
			case "familyName":
				value, err := scimString(rawVal, "value.familyName", 255, false)
				if err != nil {
					return err
				}
				v := value
				patch.SetFamilyName = &v
			case "name":
				given, family, err := scimDecodeName(rawVal)
				if err != nil {
					return err
				}
				g, f := given, family
				patch.SetGivenName = &g
				patch.SetFamilyName = &f
			case "emails":
				emails, err := scimDecodeEmails(rawVal)
				if err != nil {
					return err
				}
				patch.SetEmails = emails
				patch.ReplaceEmails = true
			}
		}
		return nil
	}
	switch op.Path {
	case "active":
		if op.Op == "remove" {
			return scimInvalidPath("active cannot be removed")
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimBool(op.Value, "active")
		if err != nil {
			return err
		}
		patch.SetActive = &value
	case "userName":
		if op.Op == "remove" {
			return scimInvalidPath("userName cannot be removed")
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(op.Value, "userName", 512, true)
		if err != nil {
			return err
		}
		patch.SetUserName = &value
	case "externalId":
		if op.Op == "remove" {
			patch.ClearExternalID = true
			patch.SetExternalID = nil
			return nil
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(op.Value, "externalId", 512, false)
		if err != nil {
			return err
		}
		patch.SetExternalID = &value
		patch.ClearExternalID = false
	case "displayName":
		if op.Op == "remove" {
			patch.ClearDisplayName = true
			patch.SetDisplayName = nil
			return nil
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(op.Value, "displayName", 512, false)
		if err != nil {
			return err
		}
		patch.SetDisplayName = &value
		patch.ClearDisplayName = false
	case "name.givenName":
		if op.Op == "remove" {
			patch.ClearGivenName = true
			patch.SetGivenName = nil
			return nil
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(op.Value, "name.givenName", 255, false)
		if err != nil {
			return err
		}
		patch.SetGivenName = &value
		patch.ClearGivenName = false
	case "name.familyName":
		if op.Op == "remove" {
			patch.ClearFamilyName = true
			patch.SetFamilyName = nil
			return nil
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(op.Value, "name.familyName", 255, false)
		if err != nil {
			return err
		}
		patch.SetFamilyName = &value
		patch.ClearFamilyName = false
	case "emails":
		if op.Op == "remove" {
			patch.ClearEmails = true
			patch.ReplaceEmails = false
			patch.SetEmails = nil
			return nil
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		emails, err := scimDecodeEmails(op.Value)
		if err != nil {
			return err
		}
		patch.SetEmails = emails
		patch.ReplaceEmails = true
		patch.ClearEmails = false
	default:
		return scimInvalidPath("patch path is not supported")
	}
	return nil
}

func scimDecodeMemberRefs(raw []byte, field string) ([]ceremony.SCIMMemberRef, error) {
	items, err := scimArray(raw, field, 1000)
	if err != nil {
		return nil, err
	}
	out := make([]ceremony.SCIMMemberRef, 0, len(items))
	for i, item := range items {
		prefix := fmt.Sprintf("%s[%d]", field, i)
		obj, err := scimObject(item, prefix, map[string]bool{
			"value": true, "display": true, "$ref": true,
		})
		if err != nil {
			return nil, err
		}
		valueRaw, ok := obj["value"]
		if !ok {
			return nil, scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(valueRaw, prefix+".value", 64, true)
		if err != nil {
			return nil, err
		}
		ref := ceremony.SCIMMemberRef{Value: value}
		if v, ok := obj["display"]; ok {
			ref.Display, err = scimString(v, prefix+".display", 512, false)
			if err != nil {
				return nil, err
			}
		}
		if v, ok := obj["$ref"]; ok {
			ref.Ref, err = scimString(v, prefix+".$ref", 1024, false)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, ref)
	}
	return out, nil
}

type scimDecodedGroupRequest struct {
	ID    string
	Input ceremony.SCIMGroupCreateInput
}

func scimDecodeGroupRequest(raw []byte, create bool) (*scimDecodedGroupRequest, error) {
	if err := scimValidateStrictJSON(raw); err != nil {
		return nil, err
	}
	obj, err := scimObject(raw, "group", map[string]bool{
		"schemas": true, "id": true, "externalId": true, "displayName": true,
		"members": true, "meta": true,
	})
	if err != nil {
		return nil, err
	}
	schemasRaw, ok := obj["schemas"]
	if !ok {
		return nil, scimInvalidValue("schemas is required")
	}
	if err := scimSchemas(schemasRaw, scimGroupSchema); err != nil {
		return nil, err
	}
	out := &scimDecodedGroupRequest{}
	if v, ok := obj["id"]; ok {
		id, err := scimString(v, "id", 64, false)
		if err != nil {
			return nil, err
		}
		if create && strings.TrimSpace(id) != "" {
			return nil, scimDecodeError(ceremony.SCIMCodeInvalidRequest, 400, "mutability", "id is read-only on create")
		}
		out.ID = strings.TrimSpace(id)
	}
	if v, ok := obj["externalId"]; ok {
		out.Input.ExternalID, err = scimString(v, "externalId", 512, false)
		if err != nil {
			return nil, err
		}
	}
	displayRaw, ok := obj["displayName"]
	if !ok {
		return nil, scimInvalidValue("displayName is required")
	}
	out.Input.DisplayName, err = scimString(displayRaw, "displayName", 160, true)
	if err != nil {
		return nil, err
	}
	if v, ok := obj["members"]; ok && !scimIsJSONNull(v) {
		out.Input.Members, err = scimDecodeMemberRefs(v, "members")
		if err != nil {
			return nil, err
		}
	}
	if v, ok := obj["meta"]; ok && !scimIsJSONNull(v) {
		if _, err := scimObject(v, "meta", map[string]bool{
			"resourceType": true, "version": true, "created": true,
			"lastModified": true, "location": true,
		}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func scimDecodeGroupCreate(raw []byte) (*ceremony.SCIMGroupCreateInput, error) {
	decoded, err := scimDecodeGroupRequest(raw, true)
	if err != nil {
		return nil, err
	}
	return &decoded.Input, nil
}

func scimDecodeGroupReplace(raw []byte) (*scimDecodedGroupRequest, error) {
	return scimDecodeGroupRequest(raw, false)
}

func scimDecodeGroupPatch(raw []byte) (ceremony.SCIMGroupPatch, error) {
	ops, err := scimDecodePatchOperations(raw)
	if err != nil {
		return ceremony.SCIMGroupPatch{}, err
	}
	patch := ceremony.SCIMGroupPatch{}
	for i, opObj := range ops {
		op, err := scimDecodeOperation(opObj, i)
		if err != nil {
			return patch, err
		}
		if err := scimApplyGroupPatchOp(&patch, op, i); err != nil {
			return patch, err
		}
	}
	return patch, nil
}

func scimApplyGroupPatchOp(patch *ceremony.SCIMGroupPatch, op *scimPatchOp, index int) error {
	prefix := fmt.Sprintf("Operations[%d]", index)
	if op.Path == "" {
		if op.Op == "remove" || !op.HasVal || scimIsJSONNull(op.Value) {
			return scimInvalidValue(prefix + " requires path or object value")
		}
		obj, err := scimObject(op.Value, prefix+".value", map[string]bool{
			"displayName": true, "externalId": true, "members": true,
		})
		if err != nil {
			return err
		}
		for key, rawVal := range obj {
			switch key {
			case "displayName":
				value, err := scimString(rawVal, "value.displayName", 160, true)
				if err != nil {
					return err
				}
				v := value
				patch.SetDisplayName = &v
			case "externalId":
				value, err := scimString(rawVal, "value.externalId", 512, false)
				if err != nil {
					return err
				}
				v := value
				patch.SetExternalID = &v
			case "members":
				refs, err := scimDecodeMemberRefs(rawVal, "value.members")
				if err != nil {
					return err
				}
				if op.Op == "add" {
					patch.AddMembers = append(patch.AddMembers, refs...)
				} else {
					r := refs
					patch.ReplaceMembers = &r
				}
			}
		}
		return nil
	}
	switch op.Path {
	case "displayName":
		if op.Op == "remove" {
			return scimInvalidPath("displayName cannot be removed")
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(op.Value, "displayName", 160, true)
		if err != nil {
			return err
		}
		patch.SetDisplayName = &value
	case "externalId":
		if op.Op == "remove" {
			patch.ClearExternalID = true
			patch.SetExternalID = nil
			return nil
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		value, err := scimString(op.Value, "externalId", 512, false)
		if err != nil {
			return err
		}
		patch.SetExternalID = &value
		patch.ClearExternalID = false
	case "members":
		if op.Op == "remove" {
			if op.HasVal {
				refs, err := scimDecodeMemberRefs(op.Value, "members")
				if err != nil {
					return err
				}
				for _, ref := range refs {
					patch.RemoveMembers = append(patch.RemoveMembers, ref.Value)
				}
				return nil
			}
			return scimInvalidValue(prefix + ".value is required")
		}
		if !op.HasVal {
			return scimInvalidValue(prefix + ".value is required")
		}
		refs, err := scimDecodeMemberRefs(op.Value, "members")
		if err != nil {
			return err
		}
		if op.Op == "add" {
			patch.AddMembers = append(patch.AddMembers, refs...)
		} else {
			r := refs
			patch.ReplaceMembers = &r
		}
	default:
		if strings.HasPrefix(op.Path, "members[") && op.Op == "remove" {
			memberID, err := scimParseMemberFilterPath(op.Path)
			if err != nil {
				return err
			}
			patch.RemoveMembers = append(patch.RemoveMembers, memberID)
			return nil
		}
		return scimInvalidPath("patch path is not supported")
	}
	return nil
}

func scimParseMemberFilterPath(path string) (string, error) {
	if !strings.HasSuffix(path, "]") {
		return "", scimInvalidPath("members filter path is invalid")
	}
	inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(path, "members["), "]"))
	// Strict shape: value eq "<uuid>"
	parts := strings.SplitN(inner, "eq", 2)
	if len(parts) != 2 || !strings.EqualFold(strings.TrimSpace(parts[0]), "value") {
		return "", scimInvalidPath("members filter path is not supported")
	}
	valuePart := strings.TrimSpace(parts[1])
	if len(valuePart) < 2 || valuePart[0] != '"' || valuePart[len(valuePart)-1] != '"' {
		return "", scimInvalidPath("members filter path value must be quoted")
	}
	raw := valuePart[1 : len(valuePart)-1]
	var b strings.Builder
	escaped := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if escaped {
			if ch != '"' && ch != '\\' {
				return "", scimInvalidPath("members filter escape is not supported")
			}
			b.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if ch == '"' || ch < 0x20 || ch == 0x7f {
			return "", scimInvalidPath("members filter path value is invalid")
		}
		b.WriteByte(ch)
	}
	if escaped {
		return "", scimInvalidPath("members filter escape is invalid")
	}
	id := strings.TrimSpace(b.String())
	if len(id) != 36 {
		return "", scimInvalidPath("members filter path must reference a user id")
	}
	for i, ch := range id {
		switch i {
		case 8, 13, 18, 23:
			if ch != '-' {
				return "", scimInvalidPath("members filter path must reference a user id")
			}
		default:
			if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
				return "", scimInvalidPath("members filter path must reference a user id")
			}
		}
	}
	return id, nil
}

