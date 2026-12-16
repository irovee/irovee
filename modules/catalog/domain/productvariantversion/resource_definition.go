package productvariantversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_variant_versions"

var ResourceDefinition = metadata.BaseResource("ProductVariantVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"custom_schema_version":  metadata.NullableIntField("CustomSchemaVersion", "custom_schema_version"),
	"custom_values_sha256":   metadata.NullableStringField("CustomValuesSha256", "custom_values_sha256"),
	"custom_values_snapshot": metadata.JSONField("CustomValuesSnapshot", "custom_values_snapshot"),
	"product_variant_id":     metadata.UUIDField("ProductVariantID", "product_variant_id", false),
	"product_version_id":     metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"row_version":            metadata.BigIntField("RowVersion", "row_version", false),
	"status":                 metadata.EnumField("Status", "status", []string{"draft", "ready", "published", "superseded"}),
	"title":                  metadata.NullableStringField("Title", "title"),
	"version_number":         metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
