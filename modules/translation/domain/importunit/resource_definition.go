package importunit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_units"

var ResourceDefinition = metadata.BaseResource("ImportUnit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"job_id":                  metadata.StringField("JobID", "job_id", ""),
	"external_unit_id":        metadata.NullableStringField("ExternalUnitID", "external_unit_id"),
	"namespace_key":           metadata.NullableStringField("NamespaceKey", "namespace_key"),
	"key_name":                metadata.NullableStringField("KeyName", "key_name"),
	"locale_id":               metadata.NullableStringField("LocaleID", "locale_id"),
	"source_hash":             metadata.NullableStringField("SourceHash", "source_hash"),
	"message_key_id":          metadata.NullableStringField("MessageKeyID", "message_key_id"),
	"translation_revision_id": metadata.NullableStringField("TranslationRevisionID", "translation_revision_id"),
	"outcome":                 metadata.StringField("Outcome", "outcome", ""),
	"error_count":             metadata.IntField("ErrorCount", "error_count", "0"),
})
