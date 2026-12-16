package translationapproval

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translation_approvals"

var ResourceDefinition = metadata.BaseResource("TranslationApproval", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"translation_unit_id": metadata.StringField("TranslationUnitID", "translation_unit_id", ""),
	"revision_id":         metadata.StringField("RevisionID", "revision_id", ""),
	"approval_type":       metadata.StringField("ApprovalType", "approval_type", ""),
	"workflow_step_id":    metadata.NullableStringField("WorkflowStepID", "workflow_step_id"),
	"decision":            metadata.StringField("Decision", "decision", ""),
	"decided_at":          metadata.TimeField("DecidedAt", "decided_at"),
	"decided_by":          metadata.StringField("DecidedBy", "decided_by", ""),
	"comment_document_id": metadata.NullableStringField("CommentDocumentID", "comment_document_id"),
})
