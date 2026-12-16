package publicbrandsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "public_brand_snapshots"

var ResourceDefinition = metadata.BaseResource("PublicBrandSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	"digest":    metadata.StringField("Digest", "digest", ""),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":  metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"public_brand": metadata.JSONField("PublicBrand", "public_brand"),
	"revision":     metadata.BigIntField("Revision", "revision", false),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
