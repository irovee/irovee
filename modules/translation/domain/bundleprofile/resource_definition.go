package bundleprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "bundle_profiles"

var ResourceDefinition = metadata.BaseResource("BundleProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"key":                      metadata.StringField("Key", "key", ""),
	"format":                   metadata.StringField("Format", "format", ""),
	"partition_strategy":       metadata.StringField("PartitionStrategy", "partition_strategy", ""),
	"compression":              metadata.NullableStringField("Compression", "compression"),
	"max_bundle_size":          metadata.NullableIntField("MaxBundleSize", "max_bundle_size"),
	"include_source":           metadata.BoolField("IncludeSource", "include_source", "false"),
	"fallback_materialization": metadata.BoolField("FallbackMaterialization", "fallback_materialization", "false"),
	"current_version":          metadata.IntField("CurrentVersion", "current_version", "1"),
	"status":                   metadata.StringField("Status", "status", ""),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
})
