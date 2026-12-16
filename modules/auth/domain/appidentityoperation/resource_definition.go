package appidentityoperation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_identity_operations"

var ResourceDefinition = metadata.BaseResource("AppIdentityOperation", TableName, map[string]metadata.FieldDefinition{
	"application_id":   metadata.UUIDField("ApplicationID", "application_id", false),
	"idempotency_key":  metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"operation":        metadata.StringField("Operation", "operation", ""),
	"request_digest":   metadata.StringField("RequestDigest", "request_digest", ""),
	"response_payload": metadata.JSONField("ResponsePayload", "response_payload"),
})
