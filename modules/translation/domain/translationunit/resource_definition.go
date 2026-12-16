package translationunit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translation_units"

var ResourceDefinition = metadata.BaseResource("TranslationUnit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"message_key_id":      metadata.StringField("MessageKeyID", "message_key_id", ""),
	"target_locale_id":    metadata.StringField("TargetLocaleID", "target_locale_id", ""),
	"unit_type":           metadata.StringField("UnitType", "unit_type", ""),
	"current_revision_id": metadata.NullableStringField("CurrentRevisionID", "current_revision_id"),
	"workflow_state":      metadata.StringField("WorkflowState", "workflow_state", ""),
	"assignment_id":       metadata.NullableStringField("AssignmentID", "assignment_id"),
	"locked_by":           metadata.NullableStringField("LockedBy", "locked_by"),
	"lock_expires_at":     metadata.NullableTimeField("LockExpiresAt", "lock_expires_at"),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
})
