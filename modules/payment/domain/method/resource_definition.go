package method

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "methods"

var ResourceDefinition = metadata.BaseResource("Method", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"owner_module":        metadata.StringField("OwnerModule", "owner_module", ""),
	"owner_type":          metadata.StringField("OwnerType", "owner_type", ""),
	"owner_id":            metadata.StringField("OwnerID", "owner_id", ""),
	"type":                metadata.StringField("Type", "type", ""),
	"status":              metadata.StringField("Status", "status", ""),
	"label":               metadata.NullableStringField("Label", "label"),
	"provider_method_ref": metadata.NullableStringField("ProviderMethodRef", "provider_method_ref"),
	"mandate_ref":         metadata.NullableStringField("MandateRef", "mandate_ref"),
	"reusable":            metadata.BoolField("Reusable", "reusable", "false"),
})
