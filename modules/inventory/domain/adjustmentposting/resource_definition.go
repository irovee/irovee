package adjustmentposting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "adjustment_postings"

var ResourceDefinition = metadata.BaseResource("AdjustmentPosting", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"request_id":             metadata.UUIDField("RequestID", "request_id", false),
	"transaction_id":         metadata.UUIDField("TransactionID", "transaction_id", false),
	"accounting_posting_ref": metadata.UUIDField("AccountingPostingRef", "accounting_posting_ref", true),
	"posted_at":              metadata.TimeField("PostedAt", "posted_at"),
	"posted_by":              metadata.UUIDField("PostedBy", "posted_by", true),
	"reversal_posting_id":    metadata.UUIDField("ReversalPostingID", "reversal_posting_id", true),
})
