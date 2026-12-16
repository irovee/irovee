package grade

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "grades"

var ResourceDefinition = metadata.BaseResource("Grade", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"code":           metadata.StringField("Code", "code", ""),
	"description":    metadata.TextField("Description", "description"),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"grade_order":    metadata.IntField("GradeOrder", "grade_order", ""),
	"name":           metadata.StringField("Name", "name", ""),
	"status":         metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
