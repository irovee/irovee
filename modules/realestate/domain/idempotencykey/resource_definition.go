package idempotencykey

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idempotency_keys"

var ResourceDefinition = metadata.BaseResource("IdempotencyKey", TableName, map[string]metadata.FieldDefinition{
	"legacy_id":       metadata.BigIntField("LegacyID", "legacy_id", true),
	"operation":       metadata.StringField("Operation", "operation", ""),
	"owner_type":      metadata.StringField("OwnerType", "owner_type", ""),
	"owner_id":        metadata.StringField("OwnerID", "owner_id", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_hash":    metadata.StringField("RequestHash", "request_hash", ""),
	"status":          metadata.StringField("Status", "status", ""),
	"response_status": metadata.IntField("ResponseStatus", "response_status", "0"),
	"response_body":   metadata.JSONField("ResponseBody", "response_body"),
	"expires_at":      metadata.TimeField("ExpiresAt", "expires_at"),
})
