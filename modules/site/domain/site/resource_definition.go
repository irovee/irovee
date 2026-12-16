package site

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sites"

var ResourceDefinition = metadata.BaseResource("Site", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"contact_settings":        metadata.JSONField("ContactSettings", "contact_settings"),
	"domain":                  metadata.NullableStringField("Domain", "domain"),
	"handle":                  metadata.StringField("Handle", "handle", ""),
	"name":                    metadata.StringField("Name", "name", ""),
	"published_at":            metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_version":       metadata.NullableStringField("PublishedVersion", "published_version"),
	"seo_defaults":            metadata.JSONField("SeoDefaults", "seo_defaults"),
	"status":                  metadata.EnumField("Status", "status", []string{"draft", "published", "unpublished", "archived"}),
	"supported_modules":       metadata.JSONField("SupportedModules", "supported_modules"),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":              metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":              metadata.NullableStringField("UpdatedBy", "updated_by"),
	"source_module":           metadata.NullableStringField("SourceModule", "source_module"),
	"source_resource_id":      metadata.NullableStringField("SourceResourceID", "source_resource_id"),
	"template_detached_at":    metadata.NullableTimeField("TemplateDetachedAt", "template_detached_at"),
	"template_digest":         metadata.NullableStringField("TemplateDigest", "template_digest"),
	"template_key":            metadata.NullableStringField("TemplateKey", "template_key"),
	"template_synced_digest":  metadata.NullableStringField("TemplateSyncedDigest", "template_synced_digest"),
	"template_synced_version": metadata.NullableStringField("TemplateSyncedVersion", "template_synced_version"),
	"template_version":        metadata.NullableStringField("TemplateVersion", "template_version"),
})
