package idempotencykey

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idempotency_keys"

var ResourceDefinition = metadata.BaseResource("IdempotencyKey", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"actor_id":           metadata.StringField("ActorID", "actor_id", ""),
	"endpoint":           metadata.StringField("Endpoint", "endpoint", ""),
	"idempotency_key":    metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_hash":       metadata.StringField("RequestHash", "request_hash", ""),
	"status":             metadata.StringField("Status", "status", ""),
	"response_body":      metadata.JSONField("ResponseBody", "response_body"),
	"recoverable_reason": metadata.TextField("RecoverableReason", "recoverable_reason"),
	"expires_at":         metadata.TimeField("ExpiresAt", "expires_at"),
})
