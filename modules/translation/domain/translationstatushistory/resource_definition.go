package translationstatushistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translation_status_history"

var ResourceDefinition = metadata.BaseResource("TranslationStatusHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"translation_unit_id":  metadata.StringField("TranslationUnitID", "translation_unit_id", ""),
	"from_state":           metadata.NullableStringField("FromState", "from_state"),
	"to_state":             metadata.StringField("ToState", "to_state", ""),
	"revision_id":          metadata.NullableStringField("RevisionID", "revision_id"),
	"reason_code":          metadata.NullableStringField("ReasonCode", "reason_code"),
	"occurred_at":          metadata.TimeField("OccurredAt", "occurred_at"),
	"actor_id":             metadata.NullableStringField("ActorID", "actor_id"),
	"workflow_instance_id": metadata.NullableStringField("WorkflowInstanceID", "workflow_instance_id"),
})
