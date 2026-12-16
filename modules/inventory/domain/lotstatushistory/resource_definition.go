package lotstatushistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lot_status_history"

var ResourceDefinition = metadata.BaseResource("LotStatusHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"lot_id":       metadata.UUIDField("LotID", "lot_id", false),
	"from_status":  metadata.TextField("FromStatus", "from_status"),
	"to_status":    metadata.EnumField("ToStatus", "to_status", []string{"active", "quarantine", "expired", "released", "recalled"}),
	"reason_code":  metadata.NullableStringField("ReasonCode", "reason_code"),
	"effective_at": metadata.TimeField("EffectiveAt", "effective_at"),
	"workflow_ref": metadata.UUIDField("WorkflowRef", "workflow_ref", true),
	"changed_by":   metadata.UUIDField("ChangedBy", "changed_by", true),
})
