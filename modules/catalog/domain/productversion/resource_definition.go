package productversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_versions"

var ResourceDefinition = metadata.BaseResource("ProductVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"brand_id":               metadata.UUIDField("BrandID", "brand_id", true),
	"custom_schema_version":  metadata.NullableIntField("CustomSchemaVersion", "custom_schema_version"),
	"custom_values_sha256":   metadata.NullableStringField("CustomValuesSha256", "custom_values_sha256"),
	"custom_values_snapshot": metadata.JSONField("CustomValuesSnapshot", "custom_values_snapshot"),
	"description":            metadata.TextField("Description", "description"),
	"product_id":             metadata.UUIDField("ProductID", "product_id", false),
	"published_at":           metadata.NullableTimeField("PublishedAt", "published_at"),
	"row_version":            metadata.BigIntField("RowVersion", "row_version", false),
	"status":                 metadata.EnumField("Status", "status", []string{"draft", "validating", "validation_failed", "ready", "approved", "published", "superseded"}),
	"title":                  metadata.StringField("Title", "title", ""),
	"unit_code":              metadata.NullableStringField("UnitCode", "unit_code"),
	"version_number":         metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
