package expenseentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "expense_entries"

var ResourceDefinition = metadata.BaseResource("ExpenseEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"amount":      metadata.NumericField("Amount", "amount", false),
	"asset_id":    metadata.UUIDField("AssetID", "asset_id", false),
	"category":    metadata.EnumField("Category", "category", []string{"seed", "labour", "upkeep", "fuel", "maintenance", "crew", "fee", "tax", "manual"}),
	"currency":    metadata.StringField("Currency", "currency", ""),
	"invoice_ref": metadata.NullableStringField("InvoiceRef", "invoice_ref"),
	"note":        metadata.NullableStringField("Note", "note"),
	"occurred_at": metadata.TimeField("OccurredAt", "occurred_at"),
	"status":      metadata.EnumField("Status", "status", []string{"pending", "confirmed", "void"}),
	"vendor_ref":  metadata.NullableStringField("VendorRef", "vendor_ref"),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
