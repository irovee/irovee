package codekritiexamincident

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_incidents"

var ResourceDefinition = metadata.BaseResource("CodekritiExamIncident", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"details":       metadata.JSONField("Details", "details"),
	"evidence_refs": metadata.JSONField("EvidenceRefs", "evidence_refs"),
	"incident_type": metadata.StringField("IncidentType", "incident_type", ""),
	"occurred_at":   metadata.TimeField("OccurredAt", "occurred_at"),
	"session_id":    metadata.StringField("SessionID", "session_id", ""),
	"severity":      metadata.EnumField("Severity", "severity", []string{"info", "low", "medium", "high", "critical"}),
	"status":        metadata.EnumField("Status", "status", []string{"open", "acknowledged", "investigating", "resolved", "dismissed"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
