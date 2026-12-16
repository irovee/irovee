package customformfieldbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_form_field_bindings"

var ResourceDefinition = metadata.BaseResource("CustomFormFieldBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                        metadata.LegacyTenantField(false),
	"applicability_rule_override_json": metadata.JSONField("ApplicabilityRuleOverrideJson", "applicability_rule_override_json"),
	"default_value_override_json":      metadata.JSONField("DefaultValueOverrideJson", "default_value_override_json"),
	"display_order":                    metadata.IntField("DisplayOrder", "display_order", "0"),
	"editability_rule_override_json":   metadata.JSONField("EditabilityRuleOverrideJson", "editability_rule_override_json"),
	"field_definition_id":              metadata.UUIDField("FieldDefinitionID", "field_definition_id", false),
	"field_definition_version_id":      metadata.UUIDField("FieldDefinitionVersionID", "field_definition_version_id", false),
	"form_version_id":                  metadata.UUIDField("FormVersionID", "form_version_id", false),
	"help_text_override":               metadata.TextField("HelpTextOverride", "help_text_override"),
	"is_required_override":             metadata.NullableBoolField("IsRequiredOverride", "is_required_override"),
	"label_override":                   metadata.NullableStringField("LabelOverride", "label_override"),
	"placeholder_override":             metadata.NullableStringField("PlaceholderOverride", "placeholder_override"),
	"section_id":                       metadata.UUIDField("SectionID", "section_id", false),
	"validation_rule_override_json":    metadata.JSONField("ValidationRuleOverrideJson", "validation_rule_override_json"),
	"version":                          metadata.BigIntField("Version", "version", false),
	"visibility_rule_override_json":    metadata.JSONField("VisibilityRuleOverrideJson", "visibility_rule_override_json"),
	"created_by":                       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"field_version_reference":          metadata.NullableBoolField("FieldVersionReference", "field_version_reference"),
})
