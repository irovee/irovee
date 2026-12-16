package legalhold

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "legal_holds"

var ResourceDefinition = metadata.BaseResource("LegalHold", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"hold_reference": metadata.TextField("HoldReference", "hold_reference"),
	"reason":         metadata.TextField("Reason", "reason"),
	"status":         metadata.EnumField("Status", "status", []string{"active", "released"}),
	"effective_at":   metadata.TimeField("EffectiveAt", "effective_at"),
	"released_at":    metadata.NullableTimeField("ReleasedAt", "released_at"),
	"placed_by":      metadata.TextField("PlacedBy", "placed_by"),
	"released_by":    metadata.TextField("ReleasedBy", "released_by"),
})
