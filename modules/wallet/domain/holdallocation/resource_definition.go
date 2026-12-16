package holdallocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "hold_allocations"

var ResourceDefinition = metadata.BaseResource("HoldAllocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"amount_minor":   metadata.BigIntField("AmountMinor", "amount_minor", false),
	"captured_minor": metadata.BigIntField("CapturedMinor", "captured_minor", false),
	"credit_lot_id":  metadata.UUIDField("CreditLotID", "credit_lot_id", false),
	"hold_id":        metadata.UUIDField("HoldID", "hold_id", false),
	"released_minor": metadata.BigIntField("ReleasedMinor", "released_minor", false),
	"reversed_minor": metadata.BigIntField("ReversedMinor", "reversed_minor", false),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
