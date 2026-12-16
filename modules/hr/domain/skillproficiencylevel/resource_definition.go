package skillproficiencylevel

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "skill_proficiency_levels"

var ResourceDefinition = metadata.BaseResource("SkillProficiencyLevel", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"code":        metadata.StringField("Code", "code", ""),
	"description": metadata.TextField("Description", "description"),
	"level_order": metadata.NullableIntField("LevelOrder", "level_order"),
	"name":        metadata.StringField("Name", "name", ""),
	"skill_id":    metadata.UUIDField("SkillID", "skill_id", true),
	"status":      metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "DRAFT"}),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
