package productmedia

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_media"

var ResourceDefinition = metadata.BaseResource("ProductMedia", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"alt_text":                   metadata.NullableStringField("AltText", "alt_text"),
	"position":                   metadata.IntField("Position", "position", "0"),
	"product_document_id":        metadata.UUIDField("ProductDocumentID", "product_document_id", false),
	"product_variant_version_id": metadata.UUIDField("ProductVariantVersionID", "product_variant_version_id", true),
	"product_version_id":         metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"role":                       metadata.EnumField("Role", "role", []string{"primary", "gallery", "thumbnail", "video", "manual", "certificate"}),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
