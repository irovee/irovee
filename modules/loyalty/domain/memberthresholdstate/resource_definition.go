package memberthresholdstate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "member_threshold_states"

var ResourceDefinition = metadata.BaseResource("MemberThresholdState", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"member_id":            metadata.UUIDField("MemberID", "member_id", false),
	"threshold":            metadata.IntField("Threshold", "threshold", "7"),
	"progress":             metadata.IntField("Progress", "progress", "0"),
	"cycle_number":         metadata.BigIntField("CycleNumber", "cycle_number", false),
	"outstanding_grant_id": metadata.UUIDField("OutstandingGrantID", "outstanding_grant_id", true),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
})
