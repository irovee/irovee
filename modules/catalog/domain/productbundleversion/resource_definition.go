package productbundleversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_bundle_versions"

var ResourceDefinition = metadata.BaseResource("ProductBundleVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"bundle_id":         metadata.UUIDField("BundleID", "bundle_id", false),
	"checksum":          metadata.StringField("Checksum", "checksum", ""),
	"commercial_policy": metadata.JSONField("CommercialPolicy", "commercial_policy"),
	"effective_from":    metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":      metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"pricing_behavior":  metadata.EnumField("PricingBehavior", "pricing_behavior", []string{"component_sum", "bundle_price", "allocated"}),
	"published_at":      metadata.NullableTimeField("PublishedAt", "published_at"),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "ready", "published", "superseded", "retired"}),
	"version_number":    metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
