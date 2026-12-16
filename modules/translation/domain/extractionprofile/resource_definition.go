package extractionprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extraction_profiles"

var ResourceDefinition = metadata.BaseResource("ExtractionProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"key":                           metadata.StringField("Key", "key", ""),
	"source_type":                   metadata.StringField("SourceType", "source_type", ""),
	"parser_key":                    metadata.StringField("ParserKey", "parser_key", ""),
	"parser_version":                metadata.StringField("ParserVersion", "parser_version", ""),
	"include_exclude_patterns_json": metadata.JSONField("IncludeExcludePatternsJson", "include_exclude_patterns_json"),
	"key_generation_policy_id":      metadata.NullableStringField("KeyGenerationPolicyID", "key_generation_policy_id"),
	"status":                        metadata.StringField("Status", "status", ""),
	"created_by":                    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                    metadata.StringField("UpdatedBy", "updated_by", ""),
})
