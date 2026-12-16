package warehouse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "warehouses"

var ResourceDefinition = metadata.BaseResource("Warehouse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"description":     metadata.TextField("Description", "description"),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"name":            metadata.StringField("Name", "name", ""),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"branch_id":       metadata.TextField("BranchID", "branch_id"),
	"legal_entity_id": metadata.TextField("LegalEntityID", "legal_entity_id"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
