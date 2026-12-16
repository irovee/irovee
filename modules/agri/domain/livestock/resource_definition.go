package livestock

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "livestock"

var ResourceDefinition = metadata.BaseResource("Livestock", TableName, map[string]metadata.FieldDefinition{
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":    metadata.LegacyTenantField(false),
	"farm_id":      metadata.StringField("FarmID", "farm_id", ""),
	"kind":         metadata.StringField("Kind", "kind", ""),
	"breed":        metadata.NullableStringField("Breed", "breed"),
	"head_count":   metadata.BigIntField("HeadCount", "head_count", false),
	"production":   metadata.NullableStringField("Production", "production"),
	"health_state": metadata.EnumField("HealthState", "health_state", []string{"healthy", "watch", "sick", "quarantine", "recovered", "deceased"}),
	"status":       metadata.EnumField("Status", "status", []string{"active", "inactive", "sold", "archived"}),
})
