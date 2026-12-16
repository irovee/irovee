package intent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "intents"

var ResourceDefinition = metadata.BaseResource("Intent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"owner_module":          metadata.StringField("OwnerModule", "owner_module", ""),
	"owner_type":            metadata.StringField("OwnerType", "owner_type", ""),
	"owner_id":              metadata.StringField("OwnerID", "owner_id", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"amount_minor":          metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency":              metadata.StringField("Currency", "currency", ""),
	"provider_account_code": metadata.NullableStringField("ProviderAccountCode", "provider_account_code"),
	"payment_id":            metadata.NullableStringField("PaymentID", "payment_id"),
	"purpose":               metadata.StringField("Purpose", "purpose", ""),
	"merchant_mode":         metadata.EnumField("MerchantMode", "merchant_mode", []string{"tenant_direct", "platform_merchant"}),
	"billing_customer_ref":  metadata.NullableStringField("BillingCustomerRef", "billing_customer_ref"),
	"beneficiary_ref":       metadata.NullableStringField("BeneficiaryRef", "beneficiary_ref"),
	"mandate_ref":           metadata.NullableStringField("MandateRef", "mandate_ref"),
	"platform_fee_minor":    metadata.BigIntField("PlatformFeeMinor", "platform_fee_minor", false),
	"command_id":            metadata.UUIDField("CommandID", "command_id", true),
	"owner_version":         metadata.BigIntField("OwnerVersion", "owner_version", false),
	"currency_exponent":     metadata.IntField("CurrencyExponent", "currency_exponent", "2"),
	"capture_policy":        metadata.EnumField("CapturePolicy", "capture_policy", []string{"immediate", "on_fulfilment"}),
	"billing_account_ref":   metadata.NullableStringField("BillingAccountRef", "billing_account_ref"),
})
