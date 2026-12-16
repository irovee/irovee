package commissioningevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commissioning_events"

var ResourceDefinition = metadata.BaseResource("CommissioningEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"version_no":            metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":              metadata.UUIDField("AssetID", "asset_id", false),
	"commissioned_at":       metadata.TimeField("CommissionedAt", "commissioned_at"),
	"workflow_decision_ref": metadata.NullableStringField("WorkflowDecisionRef", "workflow_decision_ref"),
	"evidence_document_ref": metadata.NullableStringField("EvidenceDocumentRef", "evidence_document_ref"),
	"result":                metadata.EnumField("Result", "result", []string{"accepted", "rejected"}),
	"reason_code":           metadata.NullableStringField("ReasonCode", "reason_code"),
})
