package relationalprojection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "relational_projections"

var ResourceDefinition = metadata.BaseResource("RelationalProjection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"app_id":                 metadata.StringField("AppID", "app_id", ""),
	"object_key":             metadata.StringField("ObjectKey", "object_key", ""),
	"definition_version":     metadata.IntField("DefinitionVersion", "definition_version", ""),
	"physical_table_name":    metadata.StringField("PhysicalTableName", "physical_table_name", ""),
	"column_mapping_json":    metadata.JSONField("ColumnMappingJson", "column_mapping_json"),
	"state":                  metadata.EnumField("State", "state", []string{"planned", "building", "verifying", "active", "failed", "retired"}),
	"source_record_count":    metadata.BigIntField("SourceRecordCount", "source_record_count", false),
	"projected_record_count": metadata.BigIntField("ProjectedRecordCount", "projected_record_count", false),
	"source_digest":          metadata.NullableStringField("SourceDigest", "source_digest"),
	"projection_digest":      metadata.NullableStringField("ProjectionDigest", "projection_digest"),
	"version":                metadata.BigIntField("Version", "version", false),
	"environment_key":        metadata.StringField("EnvironmentKey", "environment_key", ""),
})
