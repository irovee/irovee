package orderhold

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_holds"

var ResourceDefinition = metadata.BaseResource("OrderHold", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"order_id":     metadata.UUIDField("OrderID", "order_id", false),
	"hold_type":    metadata.StringField("HoldType", "hold_type", ""),
	"reason_code":  metadata.StringField("ReasonCode", "reason_code", ""),
	"status":       metadata.EnumField("Status", "status", []string{"active", "released", "expired"}),
	"placed_at":    metadata.TimeField("PlacedAt", "placed_at"),
	"released_at":  metadata.NullableTimeField("ReleasedAt", "released_at"),
	"evidence_ref": metadata.NullableStringField("EvidenceRef", "evidence_ref"),
})
