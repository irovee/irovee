package customfieldregistryversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_field_registry_versions"

var ResourceDefinition = metadata.BaseResource("CustomFieldRegistryVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"field_definition_id":   metadata.UUIDField("FieldDefinitionID", "field_definition_id", false),
	"version_number":        metadata.IntField("VersionNumber", "version_number", ""),
	"data_type":             metadata.StringField("DataType", "data_type", ""),
	"lookup_id":             metadata.UUIDField("LookupID", "lookup_id", true),
	"entity_reference_type": metadata.NullableStringField("EntityReferenceType", "entity_reference_type"),
	"value_scope":           metadata.EnumField("ValueScope", "value_scope", []string{"ENTITY", "SUBMISSION", "SECTION_INSTANCE"}),
	"is_multivalued":        metadata.BoolField("IsMultivalued", "is_multivalued", ""),
	"is_sensitive":          metadata.BoolField("IsSensitive", "is_sensitive", ""),
	"is_encrypted":          metadata.BoolField("IsEncrypted", "is_encrypted", ""),
	"is_searchable":         metadata.BoolField("IsSearchable", "is_searchable", ""),
	"is_filterable":         metadata.BoolField("IsFilterable", "is_filterable", ""),
	"is_sortable":           metadata.BoolField("IsSortable", "is_sortable", ""),
	"is_unique":             metadata.BoolField("IsUnique", "is_unique", ""),
	"status":                metadata.EnumField("Status", "status", []string{"PUBLISHED", "ARCHIVED"}),
	"checksum":              metadata.StringField("Checksum", "checksum", ""),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"source_event_id":       metadata.UUIDField("SourceEventID", "source_event_id", false),
	"source_updated_at":     metadata.TimeField("SourceUpdatedAt", "source_updated_at"),
	"synced_at":             metadata.TimeField("SyncedAt", "synced_at"),
})
