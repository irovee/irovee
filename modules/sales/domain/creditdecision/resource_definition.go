package creditdecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "credit_decisions"

var ResourceDefinition = metadata.BaseResource("CreditDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"order_id":             metadata.UUIDField("OrderID", "order_id", false),
	"decision_ref":         metadata.StringField("DecisionRef", "decision_ref", ""),
	"decision_digest":      metadata.StringField("DecisionDigest", "decision_digest", ""),
	"outcome":              metadata.EnumField("Outcome", "outcome", []string{"approved", "declined", "review_required"}),
	"approved_limit_minor": metadata.BigIntField("ApprovedLimitMinor", "approved_limit_minor", true),
	"decided_at":           metadata.TimeField("DecidedAt", "decided_at"),
	"expires_at":           metadata.NullableTimeField("ExpiresAt", "expires_at"),
})
