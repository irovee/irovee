package variantcombinationsignature

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "variant_combination_signatures"

var ResourceDefinition = metadata.BaseResource("VariantCombinationSignature", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"product_version_id": metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"signature_sha256":   metadata.StringField("SignatureSha256", "signature_sha256", ""),
	"variant_version_id": metadata.UUIDField("VariantVersionID", "variant_version_id", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
