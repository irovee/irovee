package salepaymenttermversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sale_payment_term_versions"

var ResourceDefinition = metadata.BaseResource("SalePaymentTermVersion", TableName, map[string]metadata.FieldDefinition{
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"tenant_id":             metadata.LegacyTenantField(false),
	"booking_amount":        metadata.NumericField("BookingAmount", "booking_amount", false),
	"cancellation_policy":   metadata.StringField("CancellationPolicy", "cancellation_policy", ""),
	"currency_code":         metadata.StringField("CurrencyCode", "currency_code", ""),
	"delay_policy":          metadata.StringField("DelayPolicy", "delay_policy", ""),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"grace_days":            metadata.IntField("GraceDays", "grace_days", "0"),
	"payment_term_id":       metadata.UUIDField("PaymentTermID", "payment_term_id", false),
	"prepayment_policy":     metadata.StringField("PrepaymentPolicy", "prepayment_policy", ""),
	"published_at":          metadata.TimeField("PublishedAt", "published_at"),
	"rounding_policy":       metadata.EnumField("RoundingPolicy", "rounding_policy", []string{"currency_exponent_last_installment"}),
	"tax_adjustment_policy": metadata.StringField("TaxAdjustmentPolicy", "tax_adjustment_policy", ""),
	"total_amount":          metadata.NumericField("TotalAmount", "total_amount", false),
	"transfer_policy":       metadata.StringField("TransferPolicy", "transfer_policy", ""),
	"version_number":        metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
