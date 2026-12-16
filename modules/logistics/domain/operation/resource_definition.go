package operation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "operations"

var ResourceDefinition = metadata.BaseResource("Operation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"idempotency_key":        metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"kind":                   metadata.StringField("Kind", "kind", ""),
	"subject_id":             metadata.StringField("SubjectID", "subject_id", ""),
	"request_hash":           metadata.StringField("RequestHash", "request_hash", ""),
	"provider":               metadata.StringField("Provider", "provider", ""),
	"status":                 metadata.EnumField("Status", "status", []string{"pending", "succeeded", "failed", "outcome_unknown", "provider_succeeded", "retry_ready"}),
	"result":                 metadata.JSONField("Result", "result"),
	"provider_response":      metadata.JSONField("ProviderResponse", "provider_response"),
	"last_error":             metadata.StringField("LastError", "last_error", ""),
	"provider_operation_ref": metadata.NullableStringField("ProviderOperationRef", "provider_operation_ref"),
	"provider_result_digest": metadata.NullableStringField("ProviderResultDigest", "provider_result_digest"),
})
