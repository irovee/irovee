package journalheader

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "journal_headers"

var ResourceDefinition = metadata.BaseResource("JournalHeader", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"accounting_book_id": metadata.TextField("AccountingBookID", "accounting_book_id"),
	"currency":           metadata.StringField("Currency", "currency", ""),
	"description":        metadata.TextField("Description", "description"),
	"fiscal_period_id":   metadata.TextField("FiscalPeriodID", "fiscal_period_id"),
	"metadata_json":      metadata.JSONField("MetadataJson", "metadata_json"),
	"number":             metadata.StringField("Number", "number", ""),
	"posted_at":          metadata.NullableTimeField("PostedAt", "posted_at"),
	"posting_date":       metadata.TimeField("PostingDate", "posting_date"),
	"reversal_of_id":     metadata.TextField("ReversalOfID", "reversal_of_id"),
	"source_module":      metadata.StringField("SourceModule", "source_module", ""),
	"source_ref":         metadata.StringField("SourceRef", "source_ref", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "submitted", "approved", "posted", "reversed"}),
	"total_credit":       metadata.NumericField("TotalCredit", "total_credit", false),
	"total_debit":        metadata.NumericField("TotalDebit", "total_debit", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"revision":           metadata.IntField("Revision", "revision", "1"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
