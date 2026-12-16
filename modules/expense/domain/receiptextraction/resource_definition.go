package receiptextraction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "receipt_extractions"

var ResourceDefinition = metadata.BaseResource("ReceiptExtraction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"receipt_ref_id":        metadata.UUIDField("ReceiptRefID", "receipt_ref_id", false),
	"ai_run_ref":            metadata.StringField("AiRunRef", "ai_run_ref", ""),
	"model_release_ref":     metadata.StringField("ModelReleaseRef", "model_release_ref", ""),
	"prompt_version_ref":    metadata.NullableStringField("PromptVersionRef", "prompt_version_ref"),
	"extracted_fields_json": metadata.JSONField("ExtractedFieldsJson", "extracted_fields_json"),
	"confidence_json":       metadata.JSONField("ConfidenceJson", "confidence_json"),
	"result_hash":           metadata.StringField("ResultHash", "result_hash", ""),
	"confirmed_fields_json": metadata.JSONField("ConfirmedFieldsJson", "confirmed_fields_json"),
	"reviewed_by_ref":       metadata.NullableStringField("ReviewedByRef", "reviewed_by_ref"),
	"reviewed_at":           metadata.NullableTimeField("ReviewedAt", "reviewed_at"),
	"created_by_ref":        metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
