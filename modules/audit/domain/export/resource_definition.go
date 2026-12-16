package export

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exports"

var ResourceDefinition = metadata.BaseResource("Export", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"completed_at":  metadata.NullableTimeField("CompletedAt", "completed_at"),
	"export_number": metadata.StringField("ExportNumber", "export_number", ""),
	"file_url":      metadata.NullableStringField("FileUrl", "file_url"),
	"format":        metadata.EnumField("Format", "format", []string{"json", "csv", "parquet"}),
	"from_time":     metadata.NullableTimeField("FromTime", "from_time"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"module":        metadata.NullableStringField("Module", "module"),
	"name":          metadata.StringField("Name", "name", ""),
	"requested_by":  metadata.NullableStringField("RequestedBy", "requested_by"),
	"resource":      metadata.NullableStringField("Resource", "resource"),
	"status":        metadata.EnumField("Status", "status", []string{"requested", "running", "completed", "failed", "expired"}),
	"to_time":       metadata.NullableTimeField("ToTime", "to_time"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
