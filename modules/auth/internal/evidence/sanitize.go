package evidence

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

func trimSpace(value string) string { return strings.TrimSpace(value) }

var sensitiveSegments = map[string]struct{}{
	"password":      {},
	"passwd":        {},
	"secret":        {},
	"secrets":       {},
	"token":         {},
	"tokens":        {},
	"credential":    {},
	"credentials":   {},
	"authorization": {},
	"cookie":        {},
	"cookies":       {},
	"apikey":        {},
	"privatekey":    {},
	"email":         {},
	"otp":           {},
	"mfa":           {},
	"hash":          {},
	"hashes":        {},
	"signature":     {},
	"assertion":     {},
	"recovery":      {},
}

var sensitiveCompactFragments = []string{
	"password",
	"passwd",
	"secret",
	"token",
	"credential",
	"authorization",
	"cookie",
	"apikey",
	"privatekey",
	"otp",
	"mfasecret",
	"codehash",
	"tokenhash",
	"sessionhash",
	"recoverycode",
	"verificationcode",
	"authcode",
	"signature",
	"assertion",
	"clientsecret",
}

// isSensitiveKey rejects credential/secret-shaped metadata/payload keys.
// email_domain is explicitly safe (domain-only observability).
func isSensitiveKey(key string) bool {
	norm := strings.ToLower(strings.TrimSpace(key))
	if norm == "" {
		return true
	}
	if norm == "email_domain" || norm == "email_masked" {
		return false
	}
	compact := strings.NewReplacer("_", "", "-", "", ".", "", " ", "").Replace(norm)
	for _, fragment := range sensitiveCompactFragments {
		if strings.Contains(compact, fragment) {
			return true
		}
	}
	segments := strings.FieldsFunc(norm, func(r rune) bool {
		return r == '_' || r == '-' || r == '.' || r == ' '
	})
	for _, seg := range segments {
		if _, ok := sensitiveSegments[seg]; ok {
			return true
		}
	}
	return false
}

func truncateString(value string, max int) string {
	if max <= 0 || len(value) <= max {
		return value
	}
	return value[:max]
}

// validScalarMetadataValue matches the policy evidence scalar allowlist and
// bounds string metadata values.
func validScalarMetadataValue(value any) bool {
	switch typed := value.(type) {
	case nil, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, json.Number:
		return true
	case string:
		return len(typed) <= 512
	default:
		return false
	}
}

func normalizeScalarMetadataValue(value any) (any, bool) {
	switch typed := value.(type) {
	case nil, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, json.Number:
		return typed, true
	case string:
		return truncateString(typed, 512), true
	default:
		return nil, false
	}
}

// sanitizedMetadataValue accepts benign scalars plus bounded string slices
// (e.g. activated_application_ids). Nested maps/raw payloads are dropped.
func sanitizedMetadataValue(value any) (any, bool) {
	if scalar, ok := normalizeScalarMetadataValue(value); ok {
		return scalar, true
	}
	switch typed := value.(type) {
	case []string:
		if len(typed) > 64 {
			typed = typed[:64]
		}
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			out = append(out, truncateString(strings.TrimSpace(item), 256))
		}
		return out, true
	case []any:
		if len(typed) > 64 {
			typed = typed[:64]
		}
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			text, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, truncateString(strings.TrimSpace(text), 256))
		}
		return out, true
	default:
		return nil, false
	}
}

// sanitizeHookMetadata filters metadata to the safe allowlist, drops
// sensitive/unknown keys and non-benign values. It is intentionally
// non-failing: unknown payload keys are discarded rather than persisted.
func sanitizeHookMetadata(input map[string]any) map[string]any {
	out := make(map[string]any, len(input))
	for rawKey, value := range input {
		key := strings.TrimSpace(rawKey)
		if key == "" || isSensitiveKey(key) || !isAllowedMetadataKey(key) {
			continue
		}
		safe, ok := sanitizedMetadataValue(value)
		if !ok {
			continue
		}
		out[key] = safe
	}
	return out
}

// sanitizePayloadMap recursively redacts sensitive keys and bounds payload
// values before persistence to base.outbox. Non-sensitive event contract
// fields are preserved so consumers can replay the event.
func sanitizePayloadMap(input map[string]any) map[string]any {
	out := make(map[string]any, len(input))
	for key, value := range input {
		trimmed := strings.TrimSpace(key)
		if trimmed == "" {
			continue
		}
		if isSensitiveKey(trimmed) {
			out[trimmed] = "[REDACTED]"
			continue
		}
		out[trimmed] = sanitizePayloadValue(trimmed, value, 0)
	}
	return out
}

func sanitizePayloadValue(key string, value any, depth int) any {
	if depth > 8 {
		return "[TRUNCATED]"
	}
	if key != "" && isSensitiveKey(key) {
		return "[REDACTED]"
	}
	switch typed := value.(type) {
	case nil, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, json.Number:
		return typed
	case string:
		return truncateString(typed, 4096)
	case json.RawMessage:
		if len(typed) == 0 {
			return nil
		}
		var decoded any
		if err := json.Unmarshal(typed, &decoded); err != nil {
			return truncateString(string(typed), 4096)
		}
		return sanitizePayloadValue("", decoded, depth+1)
	case []byte:
		return truncateString(base64.StdEncoding.EncodeToString(typed), 4096)
	case []string:
		if len(typed) > 200 {
			typed = typed[:200]
		}
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, truncateString(item, 512))
		}
		return out
	case []any:
		if len(typed) > 200 {
			typed = typed[:200]
		}
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, sanitizePayloadValue("", item, depth+1))
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for childKey, childValue := range typed {
			trimmed := strings.TrimSpace(childKey)
			if trimmed == "" {
				continue
			}
			if isSensitiveKey(trimmed) {
				out[trimmed] = "[REDACTED]"
				continue
			}
			out[trimmed] = sanitizePayloadValue(trimmed, childValue, depth+1)
		}
		return out
	default:
		raw, err := json.Marshal(typed)
		if err != nil {
			return truncateString(trimSpace(strings.ReplaceAll(errString(typed), "\n", " ")), 512)
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return truncateString(string(raw), 512)
		}
		return sanitizePayloadValue("", decoded, depth+1)
	}
}

func errString(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return ""
}
