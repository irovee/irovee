package tenantprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_profiles"

var ResourceDefinition = metadata.BaseResource("TenantProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"display_name":     metadata.StringField("DisplayName", "display_name", ""),
	"logo_url":         metadata.TextField("LogoUrl", "logo_url"),
	"primary_color":    metadata.StringField("PrimaryColor", "primary_color", ""),
	"reply_to_email":   metadata.StringField("ReplyToEmail", "reply_to_email", ""),
	"footer_text":      metadata.TextField("FooterText", "footer_text"),
	"default_locale":   metadata.StringField("DefaultLocale", "default_locale", ""),
	"timezone":         metadata.StringField("Timezone", "timezone", ""),
	"bootstrap_status": metadata.StringField("BootstrapStatus", "bootstrap_status", ""),
	"initialized_at":   metadata.TimeField("InitializedAt", "initialized_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
