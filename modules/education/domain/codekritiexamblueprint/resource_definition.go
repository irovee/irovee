package codekritiexamblueprint

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_blueprints"

var ResourceDefinition = metadata.BaseResource("CodekritiExamBlueprint", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"active":         metadata.BoolField("Active", "active", "true"),
	"form_count":     metadata.IntField("FormCount", "form_count", "1"),
	"key":            metadata.StringField("Key", "key", ""),
	"name":           metadata.StringField("Name", "name", ""),
	"rules":          metadata.JSONField("Rules", "rules"),
	"selection_mode": metadata.EnumField("SelectionMode", "selection_mode", []string{"fixed", "random", "stratified", "adaptive", "multi_form"}),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
