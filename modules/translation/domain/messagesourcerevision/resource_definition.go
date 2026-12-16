package messagesourcerevision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "message_source_revisions"

var ResourceDefinition = metadata.BaseResource("MessageSourceRevision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"message_key_id":              metadata.StringField("MessageKeyID", "message_key_id", ""),
	"revision_number":             metadata.BigIntField("RevisionNumber", "revision_number", false),
	"source_locale_id":            metadata.StringField("SourceLocaleID", "source_locale_id", ""),
	"source_text":                 metadata.TextField("SourceText", "source_text"),
	"source_hash":                 metadata.NullableStringField("SourceHash", "source_hash"),
	"content_type":                metadata.StringField("ContentType", "content_type", ""),
	"message_format":              metadata.StringField("MessageFormat", "message_format", ""),
	"argument_schema_id":          metadata.NullableStringField("ArgumentSchemaID", "argument_schema_id"),
	"character_limit_policy_id":   metadata.NullableStringField("CharacterLimitPolicyID", "character_limit_policy_id"),
	"source_location_manifest_id": metadata.NullableStringField("SourceLocationManifestID", "source_location_manifest_id"),
	"application_version_id":      metadata.NullableStringField("ApplicationVersionID", "application_version_id"),
	"created_by":                  metadata.StringField("CreatedBy", "created_by", ""),
	"status":                      metadata.StringField("Status", "status", ""),
})
