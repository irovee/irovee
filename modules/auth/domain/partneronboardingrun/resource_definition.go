package partneronboardingrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_onboarding_runs"

var ResourceDefinition = metadata.BaseResource("PartnerOnboardingRun", TableName, map[string]metadata.FieldDefinition{
	"actor_id":              metadata.StringField("ActorID", "actor_id", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"version":               metadata.IntField("Version", "version", "1"),
	"request_digest":        metadata.StringField("RequestDigest", "request_digest", ""),
	"draft_json":            metadata.JSONField("DraftJson", "draft_json"),
	"readiness_json":        metadata.JSONField("ReadinessJson", "readiness_json"),
	"workflow_instance_id":  metadata.UUIDField("WorkflowInstanceID", "workflow_instance_id", true),
	"application_id":        metadata.UUIDField("ApplicationID", "application_id", true),
	"site_id":               metadata.UUIDField("SiteID", "site_id", true),
	"failure_code":          metadata.NullableStringField("FailureCode", "failure_code"),
	"failure_message":       metadata.TextField("FailureMessage", "failure_message"),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
	"onboarding_journey_id": metadata.UUIDField("OnboardingJourneyID", "onboarding_journey_id", true),
})
