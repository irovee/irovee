package disposalevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "disposal_events"

var ResourceDefinition = metadata.BaseResource("DisposalEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"version_no":            metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":              metadata.UUIDField("AssetID", "asset_id", false),
	"disposal_type":         metadata.EnumField("DisposalType", "disposal_type", []string{"sale", "scrap", "donation", "return", "loss"}),
	"disposed_at":           metadata.TimeField("DisposedAt", "disposed_at"),
	"workflow_decision_ref": metadata.StringField("WorkflowDecisionRef", "workflow_decision_ref", ""),
	"proceeds_ref":          metadata.NullableStringField("ProceedsRef", "proceeds_ref"),
	"evidence_document_ref": metadata.NullableStringField("EvidenceDocumentRef", "evidence_document_ref"),
})
