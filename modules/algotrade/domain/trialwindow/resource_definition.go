package trialwindow

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trial_windows"

var ResourceDefinition = metadata.BaseResource("TrialWindow", TableName, map[string]metadata.FieldDefinition{
	"window_id":    metadata.NullableStringField("WindowID", "window_id"),
	"completed_at": metadata.TimeField("CompletedAt", "completed_at"),
	"result":       metadata.JSONField("Result", "result"),
})
