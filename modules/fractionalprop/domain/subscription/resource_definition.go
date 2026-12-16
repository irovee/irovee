package subscription

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscriptions"

var ResourceDefinition = metadata.BaseResource("Subscription", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"asset_id":        metadata.UUIDField("AssetID", "asset_id", false),
	"holder_ref":      metadata.StringField("HolderRef", "holder_ref", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"payment_ref":     metadata.NullableStringField("PaymentRef", "payment_ref"),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"status":          metadata.EnumField("Status", "status", []string{"requested", "approved", "issued", "cancelled"}),
	"units_requested": metadata.NumericField("UnitsRequested", "units_requested", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
