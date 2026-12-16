package transactionreversal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transaction_reversals"

var ResourceDefinition = metadata.BaseResource("TransactionReversal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"original_transaction_id": metadata.UUIDField("OriginalTransactionID", "original_transaction_id", false),
	"reversal_transaction_id": metadata.UUIDField("ReversalTransactionID", "reversal_transaction_id", false),
	"reason_code":             metadata.StringField("ReasonCode", "reason_code", ""),
	"authorized_by":           metadata.UUIDField("AuthorizedBy", "authorized_by", true),
	"reversed_at":             metadata.TimeField("ReversedAt", "reversed_at"),
})
