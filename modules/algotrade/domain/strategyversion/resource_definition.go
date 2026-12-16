package strategyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "strategy_versions"

var ResourceDefinition = metadata.BaseResource("StrategyVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"change_note":                  metadata.TextField("ChangeNote", "change_note"),
	"config":                       metadata.JSONField("Config", "config"),
	"data":                         metadata.JSONField("Data", "data"),
	"schema":                       metadata.EnumField("Schema", "schema", []string{"multi_leg_v1"}),
	"status":                       metadata.StringField("Status", "status", ""),
	"strategy_id":                  metadata.StringField("StrategyID", "strategy_id", ""),
	"strategy_kind":                metadata.EnumField("StrategyKind", "strategy_kind", []string{"multi_leg"}),
	"validation_errors":            metadata.JSONField("ValidationErrors", "validation_errors"),
	"validation_status":            metadata.EnumField("ValidationStatus", "validation_status", []string{"pending", "valid", "invalid"}),
	"version":                      metadata.IntField("Version", "version", ""),
	"created_by":                   metadata.TextField("CreatedBy", "created_by"),
	"updated_by":                   metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"import_content_hash":          metadata.TextField("ImportContentHash", "import_content_hash"),
	"portable_manifest_hash":       metadata.TextField("PortableManifestHash", "portable_manifest_hash"),
	"portable_manifest_ref":        metadata.TextField("PortableManifestRef", "portable_manifest_ref"),
	"composite_feature_version_id": metadata.UUIDField("CompositeFeatureVersionID", "composite_feature_version_id", true),
})
