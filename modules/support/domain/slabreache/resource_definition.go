package slabreache

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sla_breaches"

var ResourceDefinition = metadata.BaseResource("SlaBreache", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"sla_clock_id":            metadata.UUIDField("SlaClockID", "sla_clock_id", false),
	"case_id":                 metadata.UUIDField("CaseID", "case_id", false),
	"breached_at":             metadata.TimeField("BreachedAt", "breached_at"),
	"escalation_workflow_ref": metadata.NullableStringField("EscalationWorkflowRef", "escalation_workflow_ref"),
	"status":                  metadata.StringField("Status", "status", ""),
	"version":                 metadata.BigIntField("Version", "version", false),
})
