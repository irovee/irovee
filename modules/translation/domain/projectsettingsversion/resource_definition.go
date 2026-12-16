package projectsettingsversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "project_settings_versions"

var ResourceDefinition = metadata.BaseResource("ProjectSettingsVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"project_id":                    metadata.StringField("ProjectID", "project_id", ""),
	"version":                       metadata.BigIntField("Version", "version", false),
	"locale_policy_id":              metadata.NullableStringField("LocalePolicyID", "locale_policy_id"),
	"quality_profile_id":            metadata.NullableStringField("QualityProfileID", "quality_profile_id"),
	"terminology_set_id":            metadata.NullableStringField("TerminologySetID", "terminology_set_id"),
	"memory_set_id":                 metadata.NullableStringField("MemorySetID", "memory_set_id"),
	"machine_translation_policy_id": metadata.NullableStringField("MachineTranslationPolicyID", "machine_translation_policy_id"),
	"key_policy_id":                 metadata.NullableStringField("KeyPolicyID", "key_policy_id"),
	"effective_from":                metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                  metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":                        metadata.StringField("Status", "status", ""),
	"created_by":                    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                    metadata.StringField("UpdatedBy", "updated_by", ""),
})
