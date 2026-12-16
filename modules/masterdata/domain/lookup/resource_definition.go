package lookup

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lookups"

var ResourceDefinition = metadata.BaseResource("Lookup", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"allows_hierarchy": metadata.BoolField("AllowsHierarchy", "allows_hierarchy", "false"),
	"code":             metadata.StringField("Code", "code", ""),
	"description":      metadata.TextField("Description", "description"),
	"effective_from":   metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"is_system":        metadata.BoolField("IsSystem", "is_system", "false"),
	// legacy: carried-over is_tenant_extensible (descriptor/reference, not a scope discriminator).
	"is_tenant_extensible": metadata.LegacyCarried(metadata.BoolField("IsTenantExtensible", "is_tenant_extensible", "false")),
	"label":                metadata.StringField("Label", "label", ""),
	"metadata_schema_json": metadata.JSONField("MetadataSchemaJson", "metadata_schema_json"),
	"namespace":            metadata.StringField("Namespace", "namespace", ""),
	"scope_type":           metadata.EnumField("ScopeType", "scope_type", []string{"GLOBAL", "TENANT"}),
	"status":               metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "PUBLISHED", "ARCHIVED"}),
	"version":              metadata.BigIntField("Version", "version", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"scope_key":            metadata.UUIDField("ScopeKey", "scope_key", true),
})
