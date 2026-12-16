package qualityrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quality_rules"

var ResourceDefinition = metadata.BaseResource("QualityRule", TableName, map[string]metadata.FieldDefinition{
	// legacy: carried-over owner_tenant_id (descriptor/reference, not a scope discriminator).
	"owner_tenant_id":          metadata.LegacyCarried(metadata.NullableStringField("OwnerTenantID", "owner_tenant_id")),
	"rule_code":                metadata.StringField("RuleCode", "rule_code", ""),
	"category":                 metadata.NullableStringField("Category", "category"),
	"description":              metadata.TextField("Description", "description"),
	"input_content_types_json": metadata.JSONField("InputContentTypesJson", "input_content_types_json"),
	"parameters_schema":        metadata.JSONField("ParametersSchema", "parameters_schema"),
	"default_severity":         metadata.NullableStringField("DefaultSeverity", "default_severity"),
	"engine_ref":               metadata.NullableStringField("EngineRef", "engine_ref"),
	"status":                   metadata.StringField("Status", "status", ""),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
})
