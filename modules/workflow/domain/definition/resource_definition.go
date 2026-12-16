package definition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "definitions"

var ResourceDefinition = metadata.BaseResource("Definition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"workflow_key":      metadata.StringField("WorkflowKey", "workflow_key", ""),
	"name":              metadata.StringField("Name", "name", ""),
	"description":       metadata.TextField("Description", "description"),
	"status":            metadata.StringField("Status", "status", ""),
	"active_version_id": metadata.NullableStringField("ActiveVersionID", "active_version_id"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"metadata_json":     metadata.JSONField("MetadataJson", "metadata_json"),
})
