package incomeentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "income_entries"

var ResourceDefinition = metadata.BaseResource("IncomeEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"amount":      metadata.NumericField("Amount", "amount", false),
	"asset_id":    metadata.UUIDField("AssetID", "asset_id", false),
	"currency":    metadata.StringField("Currency", "currency", ""),
	"note":        metadata.NullableStringField("Note", "note"),
	"occurred_at": metadata.TimeField("OccurredAt", "occurred_at"),
	"payment_ref": metadata.NullableStringField("PaymentRef", "payment_ref"),
	"receipt_ref": metadata.NullableStringField("ReceiptRef", "receipt_ref"),
	"source_type": metadata.EnumField("SourceType", "source_type", []string{"crop_sale", "cottage_booking", "trip_revenue", "rental", "manual"}),
	"status":      metadata.EnumField("Status", "status", []string{"pending", "confirmed", "void"}),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
