package documentcategory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "document_categories"

var ResourceDefinition = metadata.BaseResource("DocumentCategory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"code":        metadata.StringField("Code", "code", ""),
	"description": metadata.TextField("Description", "description"),
	"name":        metadata.StringField("Name", "name", ""),
	"sort_order":  metadata.NullableIntField("SortOrder", "sort_order"),
	"status":      metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "DRAFT"}),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
