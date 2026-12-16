package milestonecertificationevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "milestone_certification_events"

var ResourceDefinition = metadata.BaseResource("MilestoneCertificationEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"certification_version": metadata.IntField("CertificationVersion", "certification_version", ""),
	"decided_at":            metadata.TimeField("DecidedAt", "decided_at"),
	"event_kind":            metadata.EnumField("EventKind", "event_kind", []string{"certified", "reversed"}),
	"evidence_ref":          metadata.StringField("EvidenceRef", "evidence_ref", ""),
	"evidence_sha256":       metadata.StringField("EvidenceSha256", "evidence_sha256", ""),
	"milestone_id":          metadata.UUIDField("MilestoneID", "milestone_id", false),
	"reason_code":           metadata.NullableStringField("ReasonCode", "reason_code"),
	"reverses_event_id":     metadata.UUIDField("ReversesEventID", "reverses_event_id", true),
	"workflow_event_id":     metadata.UUIDField("WorkflowEventID", "workflow_event_id", false),
	"workflow_instance_id":  metadata.UUIDField("WorkflowInstanceID", "workflow_instance_id", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
