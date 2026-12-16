package onboardingstepstate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "onboarding_step_states"

var ResourceDefinition = metadata.BaseResource("OnboardingStepState", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"journey_id":         metadata.StringField("JourneyID", "journey_id", ""),
	"step_key":           metadata.StringField("StepKey", "step_key", ""),
	"status":             metadata.EnumField("Status", "status", []string{"locked", "available", "in_progress", "waiting_approval", "needs_changes", "completed", "skipped", "rejected", "cancelled"}),
	"revision":           metadata.BigIntField("Revision", "revision", false),
	"actor_id":           metadata.StringField("ActorID", "actor_id", ""),
	"evidence_ref":       metadata.StringField("EvidenceRef", "evidence_ref", ""),
	"evidence_digest":    metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"invalidated_reason": metadata.StringField("InvalidatedReason", "invalidated_reason", ""),
	"started_at":         metadata.NullableTimeField("StartedAt", "started_at"),
	"completed_at":       metadata.NullableTimeField("CompletedAt", "completed_at"),
	"payload":            metadata.JSONField("Payload", "payload"),
})
