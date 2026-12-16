package codekritiexamattempt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_attempts"

var ResourceDefinition = metadata.BaseResource("CodekritiExamAttempt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"attempt_number": metadata.IntField("AttemptNumber", "attempt_number", "1"),
	"delivery_state": metadata.JSONField("DeliveryState", "delivery_state"),
	"last_sequence":  metadata.BigIntField("LastSequence", "last_sequence", false),
	"session_id":     metadata.StringField("SessionID", "session_id", ""),
	"started_at":     metadata.TimeField("StartedAt", "started_at"),
	"status":         metadata.EnumField("Status", "status", []string{"active", "paused", "submitted", "autosubmitted", "grading", "scored", "voided"}),
	"submitted_at":   metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
