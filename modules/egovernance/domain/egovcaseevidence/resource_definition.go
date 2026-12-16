package egovcaseevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_case_evidence"

var ResourceDefinition = metadata.BaseResource("EgovCaseEvidence", TableName, map[string]metadata.FieldDefinition{
	"case_id":       metadata.UUIDField("CaseID", "case_id", false),
	"manifest_id":   metadata.UUIDField("ManifestID", "manifest_id", false),
	"evidence_role": metadata.EnumField("EvidenceRole", "evidence_role", []string{"PRIMARY", "SUPPORTING", "AGENCY_RESPONSE", "REMEDIATION", "APPEAL"}),
	"bound_at":      metadata.TimeField("BoundAt", "bound_at"),
	"row_version":   metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":    metadata.TextField("CreatedBy", "created_by"),
	"updated_by":    metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":     metadata.LegacyTenantField(false),
})
