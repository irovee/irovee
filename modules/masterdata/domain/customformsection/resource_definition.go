package customformsection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_form_sections"

var ResourceDefinition = metadata.BaseResource("CustomFormSection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"code":                 metadata.StringField("Code", "code", ""),
	"description":          metadata.TextField("Description", "description"),
	"display_order":        metadata.IntField("DisplayOrder", "display_order", "0"),
	"form_version_id":      metadata.UUIDField("FormVersionID", "form_version_id", false),
	"is_repeatable":        metadata.BoolField("IsRepeatable", "is_repeatable", "false"),
	"maximum_instances":    metadata.NullableIntField("MaximumInstances", "maximum_instances"),
	"minimum_instances":    metadata.IntField("MinimumInstances", "minimum_instances", "0"),
	"name":                 metadata.StringField("Name", "name", ""),
	"status":               metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"title":                metadata.NullableStringField("Title", "title"),
	"version":              metadata.BigIntField("Version", "version", false),
	"visibility_rule_json": metadata.JSONField("VisibilityRuleJson", "visibility_rule_json"),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
