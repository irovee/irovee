package walletcreditactivation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "wallet_credit_activations"

var ResourceDefinition = metadata.BaseResource("WalletCreditActivation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"amount_minor":         metadata.BigIntField("AmountMinor", "amount_minor", false),
	"billing_customer_id":  metadata.UUIDField("BillingCustomerID", "billing_customer_id", false),
	"currency":             metadata.StringField("Currency", "currency", ""),
	"event_id":             metadata.UUIDField("EventID", "event_id", false),
	"idempotency_key":      metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"period_end":           metadata.TimeField("PeriodEnd", "period_end"),
	"period_start":         metadata.TimeField("PeriodStart", "period_start"),
	"request_digest":       metadata.StringField("RequestDigest", "request_digest", ""),
	"status":               metadata.EnumField("Status", "status", []string{"activated", "reversed"}),
	"subject_ref":          metadata.UUIDField("SubjectRef", "subject_ref", false),
	"subscription_id":      metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"subscription_item_id": metadata.UUIDField("SubscriptionItemID", "subscription_item_id", false),
	"term_id":              metadata.UUIDField("TermID", "term_id", false),
	"wallet_program_ref":   metadata.UUIDField("WalletProgramRef", "wallet_program_ref", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
