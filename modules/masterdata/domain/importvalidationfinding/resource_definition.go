package importvalidationfinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_validation_findings"

var ResourceDefinition = metadata.BaseResource("ImportValidationFinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"import_request_id": metadata.UUIDField("ImportRequestID", "import_request_id", false),
	"item_id":           metadata.UUIDField("ItemID", "item_id", true),
	"rule_code":         metadata.StringField("RuleCode", "rule_code", ""),
	"severity":          metadata.EnumField("Severity", "severity", []string{"INFO", "WARNING", "ERROR", "BLOCKING"}),
	"field_path":        metadata.NullableStringField("FieldPath", "field_path"),
	"details_json":      metadata.JSONField("DetailsJson", "details_json"),
	"finding_digest":    metadata.StringField("FindingDigest", "finding_digest", ""),
	"resolved_at":       metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"resolution_ref":    metadata.NullableStringField("ResolutionRef", "resolution_ref"),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
})
