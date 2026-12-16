package campaign

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "campaigns"

var ResourceDefinition = metadata.BaseResource("Campaign", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"name":       metadata.StringField("Name", "name", ""),
	"handle":     metadata.StringField("Handle", "handle", ""),
	"objective":  metadata.NullableStringField("Objective", "objective"),
	"start_at":   metadata.NullableStringField("StartAt", "start_at"),
	"end_at":     metadata.NullableStringField("EndAt", "end_at"),
	"status":     metadata.StringField("Status", "status", ""),
	"metadata":   metadata.JSONField("Metadata", "metadata"),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
})
