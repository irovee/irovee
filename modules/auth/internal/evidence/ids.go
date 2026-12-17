package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

func isUUID(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return false
	}
	for i, c := range value {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

// isUUIDv7 checks the UUID shape plus the pilot *_tenant_v7 CHECK predicate
// (substring position 15 is '7'), so invalid tenants fail before SQL.
func isUUIDv7(value string) bool {
	value = strings.TrimSpace(value)
	return isUUID(value) && value[14] == '7'
}

func normalizeUUID(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func deterministicUUIDv7(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	var b [16]byte
	copy(b[:], sum[:16])
	b[6] = (b[6] & 0x0f) | 0x70
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func canonicalJSON(value any) ([]byte, error) {
	return json.Marshal(value)
}
