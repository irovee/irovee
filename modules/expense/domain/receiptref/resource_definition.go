package receiptref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "receipt_refs"

var ResourceDefinition = metadata.BaseResource("ReceiptRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"report_line_id":       metadata.UUIDField("ReportLineID", "report_line_id", false),
	"document_version_ref": metadata.StringField("DocumentVersionRef", "document_version_ref", ""),
	"document_checksum":    metadata.StringField("DocumentChecksum", "document_checksum", ""),
	"receipt_date":         metadata.NullableTimeField("ReceiptDate", "receipt_date"),
	"receipt_amount":       metadata.NumericField("ReceiptAmount", "receipt_amount", true),
	"currency_code":        metadata.NullableStringField("CurrencyCode", "currency_code"),
	"verification_status":  metadata.EnumField("VerificationStatus", "verification_status", []string{"pending", "confirmed", "rejected", "quarantined"}),
	"confirmed_by_ref":     metadata.NullableStringField("ConfirmedByRef", "confirmed_by_ref"),
	"confirmed_at":         metadata.NullableTimeField("ConfirmedAt", "confirmed_at"),
	"status":               metadata.EnumField("Status", "status", []string{"active", "replaced", "removed"}),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":       metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":       metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
