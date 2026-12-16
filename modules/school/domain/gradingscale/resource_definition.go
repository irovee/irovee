package gradingscale

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "grading_scales"

var ResourceDefinition = metadata.BaseResource("GradingScale", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"code":           metadata.StringField("Code", "code", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"name":           metadata.StringField("Name", "name", ""),
	"scale_type":     metadata.EnumField("ScaleType", "scale_type", []string{"LETTER", "PERCENTAGE", "POINT", "DESCRIPTOR"}),
	"school_id":      metadata.UUIDField("SchoolID", "school_id", false),
	"status":         metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":        metadata.BigIntField("Version", "version", false),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
