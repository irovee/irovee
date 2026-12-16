package dispute

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "disputes"

var ResourceDefinition = metadata.BaseResource("Dispute", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"command_id":           metadata.UUIDField("CommandID", "command_id", false),
	"payment_id":           metadata.UUIDField("PaymentID", "payment_id", false),
	"provider_dispute_ref": metadata.StringField("ProviderDisputeRef", "provider_dispute_ref", ""),
	"dispute_type":         metadata.StringField("DisputeType", "dispute_type", ""),
	"status":               metadata.StringField("Status", "status", ""),
	"amount_minor":         metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":        metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":    metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
})
