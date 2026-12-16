package postingbatchitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "posting_batch_items"

var ResourceDefinition = metadata.BaseResource("PostingBatchItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"batch_id":                    metadata.UUIDField("BatchID", "batch_id", false),
	"source_document_type":        metadata.StringField("SourceDocumentType", "source_document_type", ""),
	"source_document_id":          metadata.UUIDField("SourceDocumentID", "source_document_id", false),
	"accounting_journal_entry_id": metadata.UUIDField("AccountingJournalEntryID", "accounting_journal_entry_id", true),
	"journal_version":             metadata.BigIntField("JournalVersion", "journal_version", true),
	"status":                      metadata.EnumField("Status", "status", []string{"posted", "rejected", "reconciliation_failed"}),
	"error_code":                  metadata.NullableStringField("ErrorCode", "error_code"),
	"processed_at":                metadata.TimeField("ProcessedAt", "processed_at"),
	"result_digest":               metadata.StringField("ResultDigest", "result_digest", ""),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
})
