package conditionassessment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "condition_assessments"

var ResourceDefinition = metadata.BaseResource("ConditionAssessment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"version_no":            metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":              metadata.UUIDField("AssetID", "asset_id", false),
	"assessed_at":           metadata.TimeField("AssessedAt", "assessed_at"),
	"condition_code":        metadata.EnumField("ConditionCode", "condition_code", []string{"excellent", "good", "fair", "poor", "unsafe"}),
	"assessor_ref":          metadata.UUIDField("AssessorRef", "assessor_ref", false),
	"notes":                 metadata.TextField("Notes", "notes"),
	"evidence_document_ref": metadata.NullableStringField("EvidenceDocumentRef", "evidence_document_ref"),
})
