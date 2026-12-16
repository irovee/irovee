package messagesourcelocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "message_source_locations"

var ResourceDefinition = metadata.BaseResource("MessageSourceLocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"source_revision_id": metadata.StringField("SourceRevisionID", "source_revision_id", ""),
	"repository_path":    metadata.StringField("RepositoryPath", "repository_path", ""),
	"line_no":            metadata.NullableIntField("LineNo", "line_no"),
	"column_no":          metadata.NullableIntField("ColumnNo", "column_no"),
	"component_ref":      metadata.NullableStringField("ComponentRef", "component_ref"),
	"extraction_unit_id": metadata.NullableStringField("ExtractionUnitID", "extraction_unit_id"),
	"occurrence_hash":    metadata.NullableStringField("OccurrenceHash", "occurrence_hash"),
})
