package retentionrulemanifest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_rule_manifests"

var ResourceDefinition = metadata.BaseResource("RetentionRuleManifest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"module_name":       metadata.TextField("ModuleName", "module_name"),
	"manifest_version":  metadata.EnumField("ManifestVersion", "manifest_version", []string{"base.retention.manifest/v1"}),
	"manifest_digest":   metadata.StringField("ManifestDigest", "manifest_digest", ""),
	"manifest_json":     metadata.JSONField("ManifestJson", "manifest_json"),
	"execution_enabled": metadata.BoolField("ExecutionEnabled", "execution_enabled", "false"),
})
