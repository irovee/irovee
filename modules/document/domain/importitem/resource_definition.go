package importitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_items"

var ResourceDefinition = metadata.BaseResource("ImportItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"import_job_id":     metadata.UUIDField("ImportJobID", "import_job_id", false),
	"item_number":       metadata.BigIntField("ItemNumber", "item_number", false),
	"source_key":        metadata.StringField("SourceKey", "source_key", ""),
	"source_checksum":   metadata.StringField("SourceChecksum", "source_checksum", ""),
	"target_record_id":  metadata.UUIDField("TargetRecordID", "target_record_id", true),
	"target_version_id": metadata.UUIDField("TargetVersionID", "target_version_id", true),
	"outcome":           metadata.StringField("Outcome", "outcome", ""),
	"failure_code":      metadata.NullableStringField("FailureCode", "failure_code"),
	"processed_at":      metadata.NullableTimeField("ProcessedAt", "processed_at"),
	"status":            metadata.StringField("Status", "status", ""),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
})
