package commercecheckout

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_checkouts"

var ResourceDefinition = metadata.BaseResource("CommerceCheckout", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"cart_id":         metadata.StringField("CartID", "cart_id", ""),
	"saga_run_id":     metadata.UUIDField("SagaRunID", "saga_run_id", true),
	"actor_ref":       metadata.StringField("ActorRef", "actor_ref", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_digest":  metadata.StringField("RequestDigest", "request_digest", ""),
	"status":          metadata.StringField("Status", "status", ""),
	"failure_code":    metadata.StringField("FailureCode", "failure_code", ""),
	"version":         metadata.BigIntField("Version", "version", false),
	"input":           metadata.JSONField("Input", "input"),
	"expires_at":      metadata.TimeField("ExpiresAt", "expires_at"),
})
