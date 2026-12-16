package gradelevel

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "grade_levels"

var ResourceDefinition = metadata.BaseResource("GradeLevel", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"code":           metadata.StringField("Code", "code", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"grade_id":       metadata.UUIDField("GradeID", "grade_id", false),
	"level_order":    metadata.IntField("LevelOrder", "level_order", ""),
	"name":           metadata.StringField("Name", "name", ""),
	"status":         metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
