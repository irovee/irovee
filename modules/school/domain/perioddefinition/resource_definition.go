package perioddefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "period_definitions"

var ResourceDefinition = metadata.BaseResource("PeriodDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"campus_id":      metadata.UUIDField("CampusID", "campus_id", true),
	"code":           metadata.StringField("Code", "code", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"end_time":       metadata.TimeField("EndTime", "end_time"),
	"name":           metadata.StringField("Name", "name", ""),
	"period_index":   metadata.IntField("PeriodIndex", "period_index", ""),
	"period_type":    metadata.EnumField("PeriodType", "period_type", []string{"INSTRUCTION", "BREAK", "ASSEMBLY", "LUNCH", "ACTIVITY"}),
	"school_id":      metadata.UUIDField("SchoolID", "school_id", false),
	"start_time":     metadata.TimeField("StartTime", "start_time"),
	"status":         metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":        metadata.BigIntField("Version", "version", false),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
