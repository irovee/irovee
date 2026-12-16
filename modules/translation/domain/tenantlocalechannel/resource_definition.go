package tenantlocalechannel

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_locale_channels"

var ResourceDefinition = metadata.BaseResource("TenantLocaleChannel", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	// legacy: carried-over tenant_locale_id (descriptor/reference, not a scope discriminator).
	"tenant_locale_id":   metadata.LegacyCarried(metadata.StringField("TenantLocaleID", "tenant_locale_id", "")),
	"channel":            metadata.StringField("Channel", "channel", ""),
	"enabled":            metadata.BoolField("Enabled", "enabled", "true"),
	"fallback_locale_id": metadata.NullableStringField("FallbackLocaleID", "fallback_locale_id"),
	"bundle_profile_id":  metadata.NullableStringField("BundleProfileID", "bundle_profile_id"),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
