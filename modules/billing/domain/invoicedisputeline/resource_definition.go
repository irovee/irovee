package invoicedisputeline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "invoice_dispute_lines"

var ResourceDefinition = metadata.BaseResource("InvoiceDisputeLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"created_by": metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by": metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
