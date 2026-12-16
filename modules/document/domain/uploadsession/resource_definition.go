package uploadsession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "upload_sessions"

var ResourceDefinition = metadata.BaseResource("UploadSession", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"session_key":         metadata.StringField("SessionKey", "session_key", ""),
	"record_id":           metadata.UUIDField("RecordID", "record_id", true),
	"expected_size_bytes": metadata.BigIntField("ExpectedSizeBytes", "expected_size_bytes", false),
	"expected_checksum":   metadata.NullableStringField("ExpectedChecksum", "expected_checksum"),
	"media_type":          metadata.StringField("MediaType", "media_type", ""),
	"part_size_bytes":     metadata.BigIntField("PartSizeBytes", "part_size_bytes", false),
	"expires_at":          metadata.TimeField("ExpiresAt", "expires_at"),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
	"failure_code":        metadata.NullableStringField("FailureCode", "failure_code"),
	"status":              metadata.StringField("Status", "status", ""),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
})
