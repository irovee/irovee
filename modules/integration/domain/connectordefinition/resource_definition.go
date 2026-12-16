package connectordefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "connector_definitions"

var ResourceDefinition = metadata.BaseResource("ConnectorDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"code":          metadata.StringField("Code", "code", ""),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "active", "deprecated", "disabled"}),
	"transport":     metadata.EnumField("Transport", "transport", []string{"http", "webhook"}),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
