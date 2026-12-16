package inspection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "inspections"

var ResourceDefinition = metadata.BaseResource("Inspection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"version_no":            metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":              metadata.UUIDField("AssetID", "asset_id", false),
	"plan_id":               metadata.UUIDField("PlanID", "plan_id", true),
	"inspected_at":          metadata.TimeField("InspectedAt", "inspected_at"),
	"inspector_ref":         metadata.UUIDField("InspectorRef", "inspector_ref", false),
	"result":                metadata.EnumField("Result", "result", []string{"passed", "conditional", "failed"}),
	"evidence_document_ref": metadata.NullableStringField("EvidenceDocumentRef", "evidence_document_ref"),
})
