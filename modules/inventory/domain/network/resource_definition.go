package network

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "networks"

var ResourceDefinition = metadata.BaseResource("Network", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"name":            metadata.StringField("Name", "name", ""),
	"legal_entity_id": metadata.UUIDField("LegalEntityID", "legal_entity_id", true),
	"purpose":         metadata.NullableStringField("Purpose", "purpose"),
	"timezone":        metadata.TextField("Timezone", "timezone"),
	"status":          metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", true),
})
