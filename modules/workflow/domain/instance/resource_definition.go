package instance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "instances"

var ResourceDefinition = metadata.BaseResource("Instance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"definition_id":            metadata.StringField("DefinitionID", "definition_id", ""),
	"version_id":               metadata.StringField("VersionID", "version_id", ""),
	"business_key":             metadata.StringField("BusinessKey", "business_key", ""),
	"subject_module":           metadata.StringField("SubjectModule", "subject_module", ""),
	"subject_resource":         metadata.StringField("SubjectResource", "subject_resource", ""),
	"subject_id":               metadata.StringField("SubjectID", "subject_id", ""),
	"status":                   metadata.StringField("Status", "status", ""),
	"variables":                metadata.JSONField("Variables", "variables"),
	"result":                   metadata.JSONField("Result", "result"),
	"started_by":               metadata.StringField("StartedBy", "started_by", ""),
	"idempotency_key":          metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"revision":                 metadata.BigIntField("Revision", "revision", false),
	"started_at":               metadata.TimeField("StartedAt", "started_at"),
	"completed_at":             metadata.NullableTimeField("CompletedAt", "completed_at"),
	"cancelled_at":             metadata.NullableTimeField("CancelledAt", "cancelled_at"),
	"subject_version":          metadata.StringField("SubjectVersion", "subject_version", ""),
	"approval_input_digest":    metadata.StringField("ApprovalInputDigest", "approval_input_digest", ""),
	"fencing_token":            metadata.BigIntField("FencingToken", "fencing_token", false),
	"last_event_sequence":      metadata.BigIntField("LastEventSequence", "last_event_sequence", false),
	"last_checkpoint_sequence": metadata.BigIntField("LastCheckpointSequence", "last_checkpoint_sequence", false),
	"cancellation_reason":      metadata.NullableStringField("CancellationReason", "cancellation_reason"),
	"compensation_status":      metadata.NullableStringField("CompensationStatus", "compensation_status"),
	"compensation_ref":         metadata.NullableStringField("CompensationRef", "compensation_ref"),
})
