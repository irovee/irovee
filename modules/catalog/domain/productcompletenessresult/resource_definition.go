package productcompletenessresult

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_completeness_results"

var ResourceDefinition = metadata.BaseResource("ProductCompletenessResult", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"content_hash":         metadata.StringField("ContentHash", "content_hash", ""),
	"error_count":          metadata.IntField("ErrorCount", "error_count", "0"),
	"legal_hold_reference": metadata.NullableStringField("LegalHoldReference", "legal_hold_reference"),
	"outcome":              metadata.EnumField("Outcome", "outcome", []string{"passed", "failed"}),
	"product_version_id":   metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"result":               metadata.JSONField("Result", "result"),
	"retention_reference":  metadata.StringField("RetentionReference", "retention_reference", ""),
	"source_event_id":      metadata.UUIDField("SourceEventID", "source_event_id", false),
	"supersedes_record_id": metadata.UUIDField("SupersedesRecordID", "supersedes_record_id", true),
	"warning_count":        metadata.IntField("WarningCount", "warning_count", "0"),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
})
