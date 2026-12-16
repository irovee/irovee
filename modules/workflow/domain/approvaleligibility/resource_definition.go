package approvaleligibility

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "approval_eligibility"

var ResourceDefinition = metadata.BaseResource("ApprovalEligibility", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"round_id":       metadata.StringField("RoundID", "round_id", ""),
	"resolution_id":  metadata.StringField("ResolutionID", "resolution_id", ""),
	"principal_id":   metadata.StringField("PrincipalID", "principal_id", ""),
	"weight":         metadata.NumericField("Weight", "weight", false),
	"status":         metadata.EnumField("Status", "status", []string{"eligible", "excluded", "delegated", "superseded"}),
	"exclusion_code": metadata.NullableStringField("ExclusionCode", "exclusion_code"),
	"snapshot_hash":  metadata.StringField("SnapshotHash", "snapshot_hash", ""),
})
