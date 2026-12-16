package lookupoption

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lookup_options"

var ResourceDefinition = metadata.BaseResource("LookupOption", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"code":             metadata.StringField("Code", "code", ""),
	"description":      metadata.TextField("Description", "description"),
	"effective_from":   metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"is_default":       metadata.BoolField("IsDefault", "is_default", "false"),
	"label":            metadata.StringField("Label", "label", ""),
	"lookup_id":        metadata.UUIDField("LookupID", "lookup_id", false),
	"metadata_json":    metadata.JSONField("MetadataJson", "metadata_json"),
	"parent_option_id": metadata.UUIDField("ParentOptionID", "parent_option_id", true),
	"sort_order":       metadata.IntField("SortOrder", "sort_order", "0"),
	"status":           metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "PUBLISHED", "ARCHIVED"}),
	"system_category":  metadata.NullableStringField("SystemCategory", "system_category"),
	"version":          metadata.BigIntField("Version", "version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"scope_key":        metadata.UUIDField("ScopeKey", "scope_key", true),
})
