package distributionentitlement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "distribution_entitlements"

var ResourceDefinition = metadata.BaseResource("DistributionEntitlement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"distribution_id": metadata.UUIDField("DistributionID", "distribution_id", false),
	"gross_share":     metadata.NumericField("GrossShare", "gross_share", false),
	"holder_ref":      metadata.StringField("HolderRef", "holder_ref", ""),
	"net_share":       metadata.NumericField("NetShare", "net_share", false),
	"units":           metadata.NumericField("Units", "units", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
