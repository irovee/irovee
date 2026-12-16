package onboardingjourney

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "onboarding_journeys"

var ResourceDefinition = metadata.BaseResource("OnboardingJourney", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"flow_version_id":  metadata.StringField("FlowVersionID", "flow_version_id", ""),
	"owner_module":     metadata.StringField("OwnerModule", "owner_module", ""),
	"flow_key":         metadata.StringField("FlowKey", "flow_key", ""),
	"subject_module":   metadata.StringField("SubjectModule", "subject_module", ""),
	"subject_resource": metadata.StringField("SubjectResource", "subject_resource", ""),
	"subject_id":       metadata.StringField("SubjectID", "subject_id", ""),
	"subject_version":  metadata.StringField("SubjectVersion", "subject_version", ""),
	"occurrence_key":   metadata.StringField("OccurrenceKey", "occurrence_key", ""),
	"status":           metadata.EnumField("Status", "status", []string{"running", "completed", "cancelled"}),
	"revision":         metadata.BigIntField("Revision", "revision", false),
	"started_by":       metadata.StringField("StartedBy", "started_by", ""),
	"idempotency_key":  metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
})
