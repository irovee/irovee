package documenttype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "document_types"

var ResourceDefinition = metadata.BaseResource("DocumentType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"code":                 metadata.StringField("Code", "code", ""),
	"description":          metadata.TextField("Description", "description"),
	"document_category_id": metadata.UUIDField("DocumentCategoryID", "document_category_id", true),
	"effective_from":       metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":         metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"entity_type":          metadata.NullableStringField("EntityType", "entity_type"),
	"is_sensitive":         metadata.BoolField("IsSensitive", "is_sensitive", "false"),
	"name":                 metadata.StringField("Name", "name", ""),
	"requires_identifier":  metadata.BoolField("RequiresIdentifier", "requires_identifier", "false"),
	"status":               metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "DRAFT"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
