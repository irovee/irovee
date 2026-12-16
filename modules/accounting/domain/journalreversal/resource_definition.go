package journalreversal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "journal_reversals"

var ResourceDefinition = metadata.BaseResource("JournalReversal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"original_journal_id":   metadata.UUIDField("OriginalJournalID", "original_journal_id", false),
	"reversal_journal_id":   metadata.UUIDField("ReversalJournalID", "reversal_journal_id", false),
	"reason":                metadata.StringField("Reason", "reason", ""),
	"workflow_decision_ref": metadata.NullableStringField("WorkflowDecisionRef", "workflow_decision_ref"),
	"reversed_by":           metadata.StringField("ReversedBy", "reversed_by", ""),
	"reversed_at":           metadata.TimeField("ReversedAt", "reversed_at"),
})
