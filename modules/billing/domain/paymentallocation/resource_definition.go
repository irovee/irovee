package paymentallocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_allocations"

var ResourceDefinition = metadata.BaseResource("PaymentAllocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"allocation_status":             metadata.EnumField("AllocationStatus", "allocation_status", []string{"pending", "applied", "reversed", "reconciliation_required"}),
	"amount":                        metadata.NumericField("Amount", "amount", false),
	"billing_account_id":            metadata.UUIDField("BillingAccountID", "billing_account_id", false),
	"currency_code":                 metadata.StringField("CurrencyCode", "currency_code", ""),
	"installment_id":                metadata.UUIDField("InstallmentID", "installment_id", true),
	"invoice_id":                    metadata.UUIDField("InvoiceID", "invoice_id", true),
	"payment_event_receipt_id":      metadata.UUIDField("PaymentEventReceiptID", "payment_event_receipt_id", false),
	"source_event_id":               metadata.UUIDField("SourceEventID", "source_event_id", false),
	"created_by":                    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"payment_receipt_id":            metadata.UUIDField("PaymentReceiptID", "payment_receipt_id", true),
	"target_document_type":          metadata.NullableStringField("TargetDocumentType", "target_document_type"),
	"target_document_id":            metadata.UUIDField("TargetDocumentID", "target_document_id", true),
	"amount_minor":                  metadata.BigIntField("AmountMinor", "amount_minor", true),
	"allocated_at":                  metadata.NullableTimeField("AllocatedAt", "allocated_at"),
	"status":                        metadata.NullableStringField("Status", "status"),
	"recovery_status":               metadata.EnumField("RecoveryStatus", "recovery_status", []string{"none", "confirm", "defer", "compensation_required"}),
	"recovery_command_id":           metadata.UUIDField("RecoveryCommandID", "recovery_command_id", true),
	"recovery_reason":               metadata.TextField("RecoveryReason", "recovery_reason"),
	"recovery_source_evidence_refs": metadata.JSONField("RecoverySourceEvidenceRefs", "recovery_source_evidence_refs"),
	"recovery_request_digest":       metadata.NullableStringField("RecoveryRequestDigest", "recovery_request_digest"),
	"recovery_result_digest":        metadata.NullableStringField("RecoveryResultDigest", "recovery_result_digest"),
	"recovery_event_id":             metadata.UUIDField("RecoveryEventID", "recovery_event_id", true),
	"recovery_audit_event_id":       metadata.UUIDField("RecoveryAuditEventID", "recovery_audit_event_id", true),
	"row_version":                   metadata.BigIntField("RowVersion", "row_version", false),
})
