package connection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "connections"

var ResourceDefinition = metadata.BaseResource("Connection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"base_url":      metadata.StringField("BaseUrl", "base_url", ""),
	"connector_id":  metadata.UUIDField("ConnectorID", "connector_id", false),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.EnumField("Status", "status", []string{"inactive", "active", "degraded", "disabled"}),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
