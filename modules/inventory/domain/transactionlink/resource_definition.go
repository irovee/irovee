package transactionlink

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transaction_links"

var ResourceDefinition = metadata.BaseResource("TransactionLink", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"transaction_id":        metadata.UUIDField("TransactionID", "transaction_id", false),
	"linked_transaction_id": metadata.UUIDField("LinkedTransactionID", "linked_transaction_id", false),
	"link_type":             metadata.StringField("LinkType", "link_type", ""),
	"linked_quantity":       metadata.NumericField("LinkedQuantity", "linked_quantity", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", true),
})
