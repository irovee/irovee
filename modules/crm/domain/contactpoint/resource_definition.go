package contactpoint

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "contact_points"

var ResourceDefinition = metadata.BaseResource("ContactPoint", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"contact_id":        metadata.UUIDField("ContactID", "contact_id", false),
	"kind":              metadata.EnumField("Kind", "kind", []string{"email", "phone", "address"}),
	"usage":             metadata.TextField("Usage", "usage"),
	"value_ciphertext":  metadata.TextField("ValueCiphertext", "value_ciphertext"),
	"value_hash":        metadata.StringField("ValueHash", "value_hash", ""),
	"masked_value":      metadata.TextField("MaskedValue", "masked_value"),
	"is_primary":        metadata.BoolField("IsPrimary", "is_primary", "false"),
	"communication_ref": metadata.TextField("CommunicationRef", "communication_ref"),
	"lifecycle":         metadata.EnumField("Lifecycle", "lifecycle", []string{"active", "suspended", "revoked"}),
	"locale":            metadata.StringField("Locale", "locale", ""),
	"version":           metadata.BigIntField("Version", "version", false),
})
