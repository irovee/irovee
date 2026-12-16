package skill

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "skills"

var ResourceDefinition = metadata.BaseResource("Skill", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"code":              metadata.StringField("Code", "code", ""),
	"description":       metadata.TextField("Description", "description"),
	"name":              metadata.StringField("Name", "name", ""),
	"skill_category_id": metadata.UUIDField("SkillCategoryID", "skill_category_id", true),
	"status":            metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "DRAFT"}),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
