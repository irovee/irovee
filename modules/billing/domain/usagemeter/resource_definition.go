package usagemeter

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "usage_meters"

var ResourceDefinition = metadata.BaseResource("UsageMeter", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"aggregation": metadata.EnumField("Aggregation", "aggregation", []string{"sum", "count", "maximum", "last"}),
	"event_type":  metadata.StringField("EventType", "event_type", ""),
	"meter_key":   metadata.StringField("MeterKey", "meter_key", ""),
	"name":        metadata.StringField("Name", "name", ""),
	"status":      metadata.EnumField("Status", "status", []string{"active", "disabled", "retired"}),
	"unit":        metadata.StringField("Unit", "unit", ""),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
