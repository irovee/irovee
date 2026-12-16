package storagecutover

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storage_cutovers"

var ResourceDefinition = metadata.BaseResource("StorageCutover", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"app_id":                   metadata.StringField("AppID", "app_id", ""),
	"binding_id":               metadata.StringField("BindingID", "binding_id", ""),
	"state":                    metadata.EnumField("State", "state", []string{"planned", "provisioning", "copying", "verifying", "cutting_over", "active", "rolled_back", "failed", "catching_up", "verified", "activating", "rolling_back"}),
	"source_record_count":      metadata.BigIntField("SourceRecordCount", "source_record_count", false),
	"target_record_count":      metadata.BigIntField("TargetRecordCount", "target_record_count", false),
	"source_digest":            metadata.NullableStringField("SourceDigest", "source_digest"),
	"target_digest":            metadata.NullableStringField("TargetDigest", "target_digest"),
	"rollback_until":           metadata.NullableTimeField("RollbackUntil", "rollback_until"),
	"environment_key":          metadata.StringField("EnvironmentKey", "environment_key", ""),
	"definition_bundle_digest": metadata.NullableStringField("DefinitionBundleDigest", "definition_bundle_digest"),
	"source_watermark":         metadata.BigIntField("SourceWatermark", "source_watermark", false),
	"replayed_watermark":       metadata.BigIntField("ReplayedWatermark", "replayed_watermark", false),
	"activated_at":             metadata.NullableTimeField("ActivatedAt", "activated_at"),
	"rolled_back_at":           metadata.NullableTimeField("RolledBackAt", "rolled_back_at"),
	"error_code":               metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":            metadata.NullableStringField("ErrorMessage", "error_message"),
})
