package extractionfinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extraction_findings"

var ResourceDefinition = metadata.BaseResource("ExtractionFinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"extraction_unit_id": metadata.StringField("ExtractionUnitID", "extraction_unit_id", ""),
	"location_ref":       metadata.NullableStringField("LocationRef", "location_ref"),
	"finding_type":       metadata.NullableStringField("FindingType", "finding_type"),
	"severity":           metadata.NullableStringField("Severity", "severity"),
	"details_json":       metadata.JSONField("DetailsJson", "details_json"),
	"status":             metadata.StringField("Status", "status", ""),
	"occurred_at":        metadata.TimeField("OccurredAt", "occurred_at"),
})
