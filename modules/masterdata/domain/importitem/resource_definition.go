package importitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_items"

var ResourceDefinition = metadata.BaseResource("ImportItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"import_request_id":   metadata.UUIDField("ImportRequestID", "import_request_id", false),
	"item_number":         metadata.BigIntField("ItemNumber", "item_number", false),
	"source_key":          metadata.StringField("SourceKey", "source_key", ""),
	"source_payload_hash": metadata.StringField("SourcePayloadHash", "source_payload_hash", ""),
	"target_resource_id":  metadata.UUIDField("TargetResourceID", "target_resource_id", true),
	"outcome":             metadata.EnumField("Outcome", "outcome", []string{"PENDING", "IMPORTED", "SKIPPED", "REJECTED"}),
	"failure_code":        metadata.NullableStringField("FailureCode", "failure_code"),
	"processed_at":        metadata.NullableTimeField("ProcessedAt", "processed_at"),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
})
