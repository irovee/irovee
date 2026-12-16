package integrationreconciliation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "integration_reconciliations"

var ResourceDefinition = metadata.BaseResource("IntegrationReconciliation", TableName, map[string]metadata.FieldDefinition{
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":          metadata.LegacyTenantField(false),
	"workflow":           metadata.StringField("Workflow", "workflow", ""),
	"local_entity_type":  metadata.StringField("LocalEntityType", "local_entity_type", ""),
	"local_entity_id":    metadata.StringField("LocalEntityID", "local_entity_id", ""),
	"idempotency_key":    metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"external_owner":     metadata.StringField("ExternalOwner", "external_owner", ""),
	"external_reference": metadata.NullableStringField("ExternalReference", "external_reference"),
	"status":             metadata.StringField("Status", "status", ""),
	"failure_code":       metadata.StringField("FailureCode", "failure_code", ""),
	"attempt_count":      metadata.IntField("AttemptCount", "attempt_count", "0"),
	"next_attempt_at":    metadata.NullableTimeField("NextAttemptAt", "next_attempt_at"),
	"last_attempt_at":    metadata.NullableTimeField("LastAttemptAt", "last_attempt_at"),
	"payload_json":       metadata.JSONField("PayloadJson", "payload_json"),
	"diagnostics_json":   metadata.JSONField("DiagnosticsJson", "diagnostics_json"),
})
