package uploadpart

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "upload_parts"

var ResourceDefinition = metadata.BaseResource("UploadPart", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"session_id":        metadata.UUIDField("SessionID", "session_id", false),
	"part_number":       metadata.IntField("PartNumber", "part_number", ""),
	"size_bytes":        metadata.BigIntField("SizeBytes", "size_bytes", false),
	"checksum":          metadata.StringField("Checksum", "checksum", ""),
	"provider_part_ref": metadata.StringField("ProviderPartRef", "provider_part_ref", ""),
	"uploaded_at":       metadata.TimeField("UploadedAt", "uploaded_at"),
	"status":            metadata.StringField("Status", "status", ""),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
})
