package shift

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shifts"

var ResourceDefinition = metadata.BaseResource("Shift", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"code":             metadata.StringField("Code", "code", ""),
	"description":      metadata.TextField("Description", "description"),
	"effective_at":     metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"metadata_json":    metadata.JSONField("MetadataJson", "metadata_json"),
	"name":             metadata.StringField("Name", "name", ""),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
	"break_minutes":    metadata.IntField("BreakMinutes", "break_minutes", "0"),
	"calculation_json": metadata.JSONField("CalculationJson", "calculation_json"),
	"cross_midnight":   metadata.BoolField("CrossMidnight", "cross_midnight", "false"),
	"end_minute":       metadata.IntField("EndMinute", "end_minute", ""),
	"start_minute":     metadata.IntField("StartMinute", "start_minute", ""),
	"timezone_id":      metadata.NullableStringField("TimezoneID", "timezone_id"),
	"timezone_mode":    metadata.EnumField("TimezoneMode", "timezone_mode", []string{"inherit", "fixed"}),
})
