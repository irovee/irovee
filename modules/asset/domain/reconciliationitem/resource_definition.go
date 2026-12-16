package reconciliationitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_items"

var ResourceDefinition = metadata.BaseResource("ReconciliationItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"version_no":              metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"run_id":                  metadata.UUIDField("RunID", "run_id", false),
	"asset_id":                metadata.UUIDField("AssetID", "asset_id", true),
	"external_ref":            metadata.NullableStringField("ExternalRef", "external_ref"),
	"difference_type":         metadata.StringField("DifferenceType", "difference_type", ""),
	"details_json":            metadata.JSONField("DetailsJson", "details_json"),
	"resolution_status":       metadata.EnumField("ResolutionStatus", "resolution_status", []string{"open", "accepted", "corrected", "waived"}),
	"resolution_evidence_ref": metadata.NullableStringField("ResolutionEvidenceRef", "resolution_evidence_ref"),
})
