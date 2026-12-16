package sagarun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "saga_runs"

var ResourceDefinition = metadata.BaseResource("SagaRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"definition_name":    metadata.StringField("DefinitionName", "definition_name", ""),
	"definition_version": metadata.IntField("DefinitionVersion", "definition_version", ""),
	"business_key":       metadata.StringField("BusinessKey", "business_key", ""),
	"idempotency_key":    metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"actor_id":           metadata.StringField("ActorID", "actor_id", ""),
	"status":             metadata.StringField("Status", "status", ""),
	"input":              metadata.JSONField("Input", "input"),
	"output":             metadata.JSONField("Output", "output"),
	"error_code":         metadata.StringField("ErrorCode", "error_code", ""),
	"error_message":      metadata.StringField("ErrorMessage", "error_message", ""),
	"revision":           metadata.BigIntField("Revision", "revision", false),
})
