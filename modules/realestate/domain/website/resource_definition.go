package website

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "websites"

var ResourceDefinition = metadata.BaseResource("Website", TableName, map[string]metadata.FieldDefinition{
	"created_by":           metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":           metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":            metadata.LegacyTenantField(false),
	"name":                 metadata.StringField("Name", "name", ""),
	"handle":               metadata.StringField("Handle", "handle", ""),
	"domain":               metadata.NullableStringField("Domain", "domain"),
	"theme":                metadata.NullableStringField("Theme", "theme"),
	"primary_color":        metadata.NullableStringField("PrimaryColor", "primary_color"),
	"contact_email":        metadata.NullableStringField("ContactEmail", "contact_email"),
	"contact_phone":        metadata.NullableStringField("ContactPhone", "contact_phone"),
	"seo_description":      metadata.NullableStringField("SeoDescription", "seo_description"),
	"status":               metadata.StringField("Status", "status", ""),
	"published_at":         metadata.NullableStringField("PublishedAt", "published_at"),
	"lead_capture_enabled": metadata.BoolField("LeadCaptureEnabled", "lead_capture_enabled", "false"),
	"site_id":              metadata.NullableStringField("SiteID", "site_id"),
	"site_sync_status":     metadata.EnumField("SiteSyncStatus", "site_sync_status", []string{"unlinked", "provisioning", "linked", "failed"}),
	"scope":                metadata.EnumField("Scope", "scope", []string{"company", "project"}),
	"project_id":           metadata.NullableStringField("ProjectID", "project_id"),
})
