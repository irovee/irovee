package caseparticipant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "case_participants"

var ResourceDefinition = metadata.BaseResource("CaseParticipant", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"case_id":     metadata.UUIDField("CaseID", "case_id", false),
	"subject_ref": metadata.StringField("SubjectRef", "subject_ref", ""),
	"role":        metadata.StringField("Role", "role", ""),
	"active":      metadata.BoolField("Active", "active", "true"),
	"version":     metadata.BigIntField("Version", "version", false),
})
