package request

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "requests"

var ResourceDefinition = metadata.BaseResource("Request", TableName, map[string]metadata.FieldDefinition{
	"request_id":               metadata.StringField("RequestID", "request_id", ""),
	"tenant_id":                metadata.LegacyTenantField(false),
	"actor_id":                 metadata.StringField("ActorID", "actor_id", ""),
	"actor_type":               metadata.EnumField("ActorType", "actor_type", []string{"user", "service", "system"}),
	"caller_module":            metadata.StringField("CallerModule", "caller_module", ""),
	"purpose":                  metadata.StringField("Purpose", "purpose", ""),
	"workflow":                 metadata.StringField("Workflow", "workflow", ""),
	"status":                   metadata.EnumField("Status", "status", []string{"pending", "running", "succeeded", "failed", "cancelled"}),
	"provider":                 metadata.StringField("Provider", "provider", ""),
	"model":                    metadata.StringField("Model", "model", ""),
	"prompt_key":               metadata.StringField("PromptKey", "prompt_key", ""),
	"prompt_version_id":        metadata.UUIDField("PromptVersionID", "prompt_version_id", true),
	"input_hash":               metadata.StringField("InputHash", "input_hash", ""),
	"output_hash":              metadata.StringField("OutputHash", "output_hash", ""),
	"error_code":               metadata.StringField("ErrorCode", "error_code", ""),
	"latency_ms":               metadata.BigIntField("LatencyMs", "latency_ms", false),
	"data_classification":      metadata.EnumField("DataClassification", "data_classification", []string{"public", "internal", "confidential", "restricted"}),
	"contains_sensitive_data":  metadata.BoolField("ContainsSensitiveData", "contains_sensitive_data", "false"),
	"retention_until":          metadata.NullableTimeField("RetentionUntil", "retention_until"),
	"redaction_status":         metadata.EnumField("RedactionStatus", "redaction_status", []string{"not_required", "pending", "redacted", "failed"}),
	"encryption_key_reference": metadata.NullableStringField("EncryptionKeyReference", "encryption_key_reference"),
	"purged_at":                metadata.NullableTimeField("PurgedAt", "purged_at"),
	"completed_at":             metadata.NullableTimeField("CompletedAt", "completed_at"),
})
