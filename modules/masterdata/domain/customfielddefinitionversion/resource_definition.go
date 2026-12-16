package customfielddefinitionversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_field_definition_versions"

var ResourceDefinition = metadata.BaseResource("CustomFieldDefinitionVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"applicability_rule_json": metadata.JSONField("ApplicabilityRuleJson", "applicability_rule_json"),
	"data_type":               metadata.EnumField("DataType", "data_type", []string{"TEXT", "LONG_TEXT", "EMAIL", "PHONE", "URL", "INTEGER", "DECIMAL", "MONEY", "PERCENTAGE", "BOOLEAN", "DATE", "TIME", "DATETIME", "LOOKUP", "FILE", "ENTITY_REFERENCE"}),
	"default_value_json":      metadata.JSONField("DefaultValueJson", "default_value_json"),
	"description":             metadata.TextField("Description", "description"),
	"editability_rule_json":   metadata.JSONField("EditabilityRuleJson", "editability_rule_json"),
	"effective_from":          metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":            metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"entity_reference_type":   metadata.NullableStringField("EntityReferenceType", "entity_reference_type"),
	"field_definition_id":     metadata.UUIDField("FieldDefinitionID", "field_definition_id", false),
	"help_text":               metadata.TextField("HelpText", "help_text"),
	"is_encrypted":            metadata.BoolField("IsEncrypted", "is_encrypted", "false"),
	"is_filterable":           metadata.BoolField("IsFilterable", "is_filterable", "false"),
	"is_multivalued":          metadata.BoolField("IsMultivalued", "is_multivalued", "false"),
	"is_reportable":           metadata.BoolField("IsReportable", "is_reportable", "false"),
	"is_searchable":           metadata.BoolField("IsSearchable", "is_searchable", "false"),
	"is_sensitive":            metadata.BoolField("IsSensitive", "is_sensitive", "false"),
	"is_sortable":             metadata.BoolField("IsSortable", "is_sortable", "false"),
	"is_unique":               metadata.BoolField("IsUnique", "is_unique", "false"),
	"label":                   metadata.StringField("Label", "label", ""),
	"lookup_id":               metadata.UUIDField("LookupID", "lookup_id", true),
	"published_at":            metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":            metadata.UUIDField("PublishedBy", "published_by", true),
	"revision_number":         metadata.IntField("RevisionNumber", "revision_number", "1"),
	"status":                  metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "ARCHIVED"}),
	"validation_rules_json":   metadata.JSONField("ValidationRulesJson", "validation_rules_json"),
	"value_scope":             metadata.EnumField("ValueScope", "value_scope", []string{"ENTITY", "SUBMISSION", "SECTION_INSTANCE"}),
	"version":                 metadata.BigIntField("Version", "version", false),
	"version_number":          metadata.IntField("VersionNumber", "version_number", ""),
	"visibility_rule_json":    metadata.JSONField("VisibilityRuleJson", "visibility_rule_json"),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"is_referenceable":        metadata.NullableBoolField("IsReferenceable", "is_referenceable"),
	"lookup_scope_key":        metadata.UUIDField("LookupScopeKey", "lookup_scope_key", true),
})
