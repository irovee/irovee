package kitefillrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "kite_fill_runs"

var ResourceDefinition = metadata.BaseResource("KiteFillRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"fill_id":      metadata.StringField("FillID", "fill_id", ""),
	"session":      metadata.StringField("Session", "session", ""),
	"state":        metadata.StringField("State", "state", ""),
	"result":       metadata.JSONField("Result", "result"),
	"error":        metadata.TextField("Error", "error"),
	"started_at":   metadata.TimeField("StartedAt", "started_at"),
	"completed_at": metadata.NullableTimeField("CompletedAt", "completed_at"),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
