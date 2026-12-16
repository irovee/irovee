package response

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "responses"

var ResourceDefinition = metadata.BaseResource("Response", TableName, map[string]metadata.FieldDefinition{
	"request_id":              metadata.StringField("RequestID", "request_id", ""),
	"status":                  metadata.EnumField("Status", "status", []string{"pending", "running", "succeeded", "failed", "cancelled"}),
	"output_hash":             metadata.StringField("OutputHash", "output_hash", ""),
	"error_code":              metadata.StringField("ErrorCode", "error_code", ""),
	"content_ref":             metadata.NullableStringField("ContentRef", "content_ref"),
	"data_classification":     metadata.EnumField("DataClassification", "data_classification", []string{"public", "internal", "confidential", "restricted"}),
	"contains_sensitive_data": metadata.BoolField("ContainsSensitiveData", "contains_sensitive_data", "false"),
	"retention_until":         metadata.NullableTimeField("RetentionUntil", "retention_until"),
	"purged_at":               metadata.NullableTimeField("PurgedAt", "purged_at"),
	"tenant_id":               metadata.LegacyTenantField(false),
})
