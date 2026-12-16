package extractionunit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extraction_units"

var ResourceDefinition = metadata.BaseResource("ExtractionUnit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"run_id":           metadata.StringField("RunID", "run_id", ""),
	"source_path":      metadata.StringField("SourcePath", "source_path", ""),
	"parser_version":   metadata.StringField("ParserVersion", "parser_version", ""),
	"source_hash":      metadata.NullableStringField("SourceHash", "source_hash"),
	"discovered_count": metadata.IntField("DiscoveredCount", "discovered_count", "0"),
	"error_count":      metadata.IntField("ErrorCount", "error_count", "0"),
	"status":           metadata.StringField("Status", "status", ""),
})
