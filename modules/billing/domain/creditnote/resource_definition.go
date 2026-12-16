package creditnote

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "credit_notes"

var ResourceDefinition = metadata.BaseResource("CreditNote", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"amount":        metadata.NumericField("Amount", "amount", false),
	"code":          metadata.StringField("Code", "code", ""),
	"description":   metadata.TextField("Description", "description"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
