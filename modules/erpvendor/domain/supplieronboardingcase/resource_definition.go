package supplieronboardingcase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_onboarding_cases"

var ResourceDefinition = metadata.BaseResource("SupplierOnboardingCase", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"status":             metadata.StringField("Status", "status", ""),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":     metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":     metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":        metadata.UUIDField("SupplierID", "supplier_id", false),
	"case_number":        metadata.StringField("CaseNumber", "case_number", ""),
	"onboarding_type":    metadata.StringField("OnboardingType", "onboarding_type", ""),
	"policy_version_ref": metadata.StringField("PolicyVersionRef", "policy_version_ref", ""),
	"workflow_ref":       metadata.StringField("WorkflowRef", "workflow_ref", ""),
	"submitted_at":       metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"decision":           metadata.NullableStringField("Decision", "decision"),
	"decision_ref":       metadata.NullableStringField("DecisionRef", "decision_ref"),
	"decided_at":         metadata.NullableTimeField("DecidedAt", "decided_at"),
})
