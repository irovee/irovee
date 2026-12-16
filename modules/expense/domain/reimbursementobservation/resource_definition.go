package reimbursementobservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reimbursement_observations"

var ResourceDefinition = metadata.BaseResource("ReimbursementObservation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"reimbursement_instruction_id": metadata.UUIDField("ReimbursementInstructionID", "reimbursement_instruction_id", false),
	"owner_event_ref":              metadata.StringField("OwnerEventRef", "owner_event_ref", ""),
	"outcome":                      metadata.EnumField("Outcome", "outcome", []string{"accepted", "unknown", "partial", "settled", "failed", "cancelled", "returned"}),
	"amount":                       metadata.NumericField("Amount", "amount", true),
	"currency_code":                metadata.NullableStringField("CurrencyCode", "currency_code"),
	"owner_reference":              metadata.NullableStringField("OwnerReference", "owner_reference"),
	"observed_at":                  metadata.TimeField("ObservedAt", "observed_at"),
	"payload_digest":               metadata.StringField("PayloadDigest", "payload_digest", ""),
	"created_by_ref":               metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
