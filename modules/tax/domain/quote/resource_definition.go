package quote

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quotes"

var ResourceDefinition = metadata.BaseResource("Quote", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"command_id":                   metadata.UUIDField("CommandID", "command_id", false),
	"idempotency_key":              metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"input_digest":                 metadata.StringField("InputDigest", "input_digest", ""),
	"source_module":                metadata.StringField("SourceModule", "source_module", ""),
	"source_id":                    metadata.StringField("SourceID", "source_id", ""),
	"source_version":               metadata.BigIntField("SourceVersion", "source_version", false),
	"policy_version_id":            metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"currency_code":                metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":            metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"prices_include_tax":           metadata.BoolField("PricesIncludeTax", "prices_include_tax", ""),
	"customer_type":                metadata.EnumField("CustomerType", "customer_type", []string{"b2b", "b2c"}),
	"customer_tax_ref":             metadata.NullableStringField("CustomerTaxRef", "customer_tax_ref"),
	"exemption_certificate_ref":    metadata.NullableStringField("ExemptionCertificateRef", "exemption_certificate_ref"),
	"origin_jurisdiction_ref":      metadata.StringField("OriginJurisdictionRef", "origin_jurisdiction_ref", ""),
	"destination_jurisdiction_ref": metadata.StringField("DestinationJurisdictionRef", "destination_jurisdiction_ref", ""),
	"taxable_amount_minor":         metadata.BigIntField("TaxableAmountMinor", "taxable_amount_minor", false),
	"exempt_amount_minor":          metadata.BigIntField("ExemptAmountMinor", "exempt_amount_minor", false),
	"tax_amount_minor":             metadata.BigIntField("TaxAmountMinor", "tax_amount_minor", false),
	"total_amount_minor":           metadata.BigIntField("TotalAmountMinor", "total_amount_minor", false),
	"expires_at":                   metadata.TimeField("ExpiresAt", "expires_at"),
	"decision_digest":              metadata.StringField("DecisionDigest", "decision_digest", ""),
	"status":                       metadata.EnumField("Status", "status", []string{"quoted", "committed", "reversed", "expired"}),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
})
