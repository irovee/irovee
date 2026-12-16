package cardtoken

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "card_tokens"

var ResourceDefinition = metadata.BaseResource("CardToken", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"provider_code":   metadata.StringField("ProviderCode", "provider_code", ""),
	"provider_token":  metadata.StringField("ProviderToken", "provider_token", ""),
	"last4":           metadata.StringField("Last4", "last4", ""),
	"network":         metadata.StringField("Network", "network", ""),
	"expiry_month":    metadata.IntField("ExpiryMonth", "expiry_month", "0"),
	"expiry_year":     metadata.IntField("ExpiryYear", "expiry_year", "0"),
	"holder_name":     metadata.StringField("HolderName", "holder_name", ""),
	"consent_ref":     metadata.StringField("ConsentRef", "consent_ref", ""),
	"status":          metadata.EnumField("Status", "status", []string{"pending", "verified", "suspended"}),
	"verified_method": metadata.StringField("VerifiedMethod", "verified_method", ""),
	"verified_at":     metadata.NullableTimeField("VerifiedAt", "verified_at"),
})
