package translationrevision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translation_revisions"

var ResourceDefinition = metadata.BaseResource("TranslationRevision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"translation_unit_id":  metadata.StringField("TranslationUnitID", "translation_unit_id", ""),
	"revision_number":      metadata.BigIntField("RevisionNumber", "revision_number", false),
	"source_revision_id":   metadata.NullableStringField("SourceRevisionID", "source_revision_id"),
	"translated_text":      metadata.TextField("TranslatedText", "translated_text"),
	"normalized_text_hash": metadata.NullableStringField("NormalizedTextHash", "normalized_text_hash"),
	"structure_hash":       metadata.NullableStringField("StructureHash", "structure_hash"),
	"origin":               metadata.StringField("Origin", "origin", ""),
	"origin_ref":           metadata.NullableStringField("OriginRef", "origin_ref"),
	"author_id":            metadata.NullableStringField("AuthorID", "author_id"),
	"status":               metadata.StringField("Status", "status", ""),
})
