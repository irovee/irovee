package invoice

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "invoices"

var ResourceDefinition = metadata.BaseResource("Invoice", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"discount_cents":           metadata.BigIntField("DiscountCents", "discount_cents", false),
	"due_at":                   metadata.NullableTimeField("DueAt", "due_at"),
	"external_ref":             metadata.NullableStringField("ExternalRef", "external_ref"),
	"issued_at":                metadata.NullableTimeField("IssuedAt", "issued_at"),
	"number":                   metadata.StringField("Number", "number", ""),
	"order_id":                 metadata.UUIDField("OrderID", "order_id", true),
	"paid_at":                  metadata.NullableTimeField("PaidAt", "paid_at"),
	"row_version":              metadata.IntField("RowVersion", "row_version", "1"),
	"status":                   metadata.StringField("Status", "status", ""),
	"store_id":                 metadata.UUIDField("StoreID", "store_id", true),
	"subtotal_cents":           metadata.BigIntField("SubtotalCents", "subtotal_cents", false),
	"tax_cents":                metadata.BigIntField("TaxCents", "tax_cents", false),
	"total_cents":              metadata.BigIntField("TotalCents", "total_cents", false),
	"created_by":               metadata.TextField("CreatedBy", "created_by"),
	"updated_by":               metadata.TextField("UpdatedBy", "updated_by"),
	"invoice_demand_id":        metadata.UUIDField("InvoiceDemandID", "invoice_demand_id", true),
	"source_version":           metadata.BigIntField("SourceVersion", "source_version", true),
	"source_digest":            metadata.NullableStringField("SourceDigest", "source_digest"),
	"customer_snapshot":        metadata.JSONField("CustomerSnapshot", "customer_snapshot"),
	"billing_address_snapshot": metadata.JSONField("BillingAddressSnapshot", "billing_address_snapshot"),
	"billing_account_ref":      metadata.NullableStringField("BillingAccountRef", "billing_account_ref"),
	"currency_exponent":        metadata.IntField("CurrencyExponent", "currency_exponent", "2"),
	"split_sequence":           metadata.IntField("SplitSequence", "split_sequence", "1"),
	"split_count":              metadata.IntField("SplitCount", "split_count", "1"),
	"amount_due_minor":         metadata.BigIntField("AmountDueMinor", "amount_due_minor", false),
	"amount_paid_minor":        metadata.BigIntField("AmountPaidMinor", "amount_paid_minor", false),
	"source_event_id":          metadata.UUIDField("SourceEventID", "source_event_id", true),
})
