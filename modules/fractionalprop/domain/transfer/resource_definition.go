package transfer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transfers"

var ResourceDefinition = metadata.BaseResource("Transfer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"asset_id":        metadata.UUIDField("AssetID", "asset_id", false),
	"from_holder_ref": metadata.StringField("FromHolderRef", "from_holder_ref", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"mode":            metadata.EnumField("Mode", "mode", []string{"manual", "automatic"}),
	"reason":          metadata.NullableStringField("Reason", "reason"),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"status":          metadata.EnumField("Status", "status", []string{"requested", "approved", "executed", "rejected", "cancelled"}),
	"to_holder_ref":   metadata.StringField("ToHolderRef", "to_holder_ref", ""),
	"units":           metadata.NumericField("Units", "units", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
