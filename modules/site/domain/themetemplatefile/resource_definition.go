package themetemplatefile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "theme_template_files"

var ResourceDefinition = metadata.BaseResource("ThemeTemplateFile", TableName, map[string]metadata.FieldDefinition{
	"content_hash":     metadata.StringField("ContentHash", "content_hash", ""),
	"kind":             metadata.EnumField("Kind", "kind", []string{"manifest", "layout", "template", "section", "snippet", "config", "locale", "css", "javascript", "style", "schema", "asset", "font"}),
	"path":             metadata.StringField("Path", "path", ""),
	"theme_version_id": metadata.StringField("ThemeVersionID", "theme_version_id", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"media_type":       metadata.StringField("MediaType", "media_type", ""),
	// legacy: carried-over owner_tenant_id (descriptor/reference, not a scope discriminator).
	"owner_tenant_id": metadata.LegacyCarried(metadata.NullableStringField("OwnerTenantID", "owner_tenant_id")),
	"size_bytes":      metadata.BigIntField("SizeBytes", "size_bytes", false),
	"storage_key":     metadata.StringField("StorageKey", "storage_key", ""),
	"content":         metadata.TextField("Content", "content"),
})
