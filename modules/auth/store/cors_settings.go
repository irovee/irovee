package store

import "encoding/json"

// SettingsOriginCandidates parses the legacy client_settings origin keys
// (allowed_origins, allowed_web_origins, web_origins). Values may be JSON
// string arrays or comma-separated strings. Malformed settings yield no
// candidates; policy evaluation fails closed separately when settings are
// unreadable.
func SettingsOriginCandidates(raw string) []string {
	raw = trimSpaceASCII(raw)
	if raw == "" {
		return nil
	}
	var settings map[string]any
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return nil
	}
	keys := []string{"allowed_origins", "allowed_web_origins", "web_origins"}
	out := make([]string, 0)
	for _, key := range keys {
		value, ok := settings[key]
		if !ok {
			continue
		}
		switch typed := value.(type) {
		case []any:
			for _, item := range typed {
				if str, ok := item.(string); ok {
					out = append(out, str)
				}
			}
		case []string:
			out = append(out, typed...)
		case string:
			out = append(out, splitComma(typed)...)
		}
	}
	return out
}
