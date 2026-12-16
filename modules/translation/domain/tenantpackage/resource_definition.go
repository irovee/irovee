package tenantpackage

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_packages"

var ResourceDefinition = metadata.BaseResource("TenantPackage", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"source_revision": metadata.StringField("SourceRevision", "source_revision", ""),
	"source_sequence": metadata.BigIntField("SourceSequence", "source_sequence", false),
	"content_digest":  metadata.StringField("ContentDigest", "content_digest", ""),
	"default_locale":  metadata.StringField("DefaultLocale", "default_locale", ""),
	"enabled_locales": metadata.JSONField("EnabledLocales", "enabled_locales"),
	"fallback_chains": metadata.JSONField("FallbackChains", "fallback_chains"),
	"namespace_refs":  metadata.JSONField("NamespaceRefs", "namespace_refs"),
	"glossary_refs":   metadata.JSONField("GlossaryRefs", "glossary_refs"),
	"version":         metadata.BigIntField("Version", "version", false),
	"published_at":    metadata.TimeField("PublishedAt", "published_at"),
	"published_by":    metadata.StringField("PublishedBy", "published_by", ""),
})
