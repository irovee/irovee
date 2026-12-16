package releasemember

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "release_members"

var ResourceDefinition = metadata.BaseResource("ReleaseMember", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"release_id":              metadata.StringField("ReleaseID", "release_id", ""),
	"locale_id":               metadata.StringField("LocaleID", "locale_id", ""),
	"namespace_id":            metadata.NullableStringField("NamespaceID", "namespace_id"),
	"message_key_id":          metadata.NullableStringField("MessageKeyID", "message_key_id"),
	"source_revision_id":      metadata.StringField("SourceRevisionID", "source_revision_id", ""),
	"translation_revision_id": metadata.NullableStringField("TranslationRevisionID", "translation_revision_id"),
	"resolved_from_locale_id": metadata.NullableStringField("ResolvedFromLocaleID", "resolved_from_locale_id"),
	"value_hash":              metadata.NullableStringField("ValueHash", "value_hash"),
	"status":                  metadata.StringField("Status", "status", ""),
})
