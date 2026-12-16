package onboardingitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "onboarding_items"

var ResourceDefinition = metadata.BaseResource("OnboardingItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"onboarding_run_id":   metadata.UUIDField("OnboardingRunID", "onboarding_run_id", false),
	"source_locator":      metadata.StringField("SourceLocator", "source_locator", ""),
	"target_type":         metadata.StringField("TargetType", "target_type", ""),
	"proposed_value_json": metadata.JSONField("ProposedValueJson", "proposed_value_json"),
	"approved_value_json": metadata.JSONField("ApprovedValueJson", "approved_value_json"),
	"confidence":          metadata.NumericField("Confidence", "confidence", true),
	"issue_codes_json":    metadata.JSONField("IssueCodesJson", "issue_codes_json"),
	"review_decision":     metadata.NullableStringField("ReviewDecision", "review_decision"),
	"reviewed_by_ref":     metadata.NullableStringField("ReviewedByRef", "reviewed_by_ref"),
	"reviewed_at":         metadata.NullableTimeField("ReviewedAt", "reviewed_at"),
	"created_by_ref":      metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
