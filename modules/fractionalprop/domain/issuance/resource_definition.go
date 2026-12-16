package issuance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "issuances"

var ResourceDefinition = metadata.BaseResource("Issuance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"asset_id":        metadata.UUIDField("AssetID", "asset_id", false),
	"holder_ref":      metadata.StringField("HolderRef", "holder_ref", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"subscription_id": metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"units":           metadata.NumericField("Units", "units", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
