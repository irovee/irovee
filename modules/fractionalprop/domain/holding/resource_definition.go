package holding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "holdings"

var ResourceDefinition = metadata.BaseResource("Holding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"asset_id":    metadata.UUIDField("AssetID", "asset_id", false),
	"holder_ref":  metadata.StringField("HolderRef", "holder_ref", ""),
	"row_version": metadata.BigIntField("RowVersion", "row_version", false),
	"status":      metadata.EnumField("Status", "status", []string{"active", "locked", "closed"}),
	"units":       metadata.NumericField("Units", "units", false),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
