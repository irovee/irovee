package idempotencykey

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idempotency_keys"

var ResourceDefinition = metadata.BaseResource("IdempotencyKey", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"operation":       metadata.StringField("Operation", "operation", ""),
	"request_hash":    metadata.StringField("RequestHash", "request_hash", ""),
	"response_json":   metadata.JSONField("ResponseJson", "response_json"),
	"subject_id":      metadata.StringField("SubjectID", "subject_id", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
