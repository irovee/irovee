package ideacompliancenote

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idea_compliance_notes"

var ResourceDefinition = metadata.BaseResource("IdeaComplianceNote", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"idea_id":     metadata.StringField("IdeaID", "idea_id", ""),
	"note":        metadata.TextField("Note", "note"),
	"note_type":   metadata.EnumField("NoteType", "note_type", []string{"investment", "job_safety", "affiliate", "scheme_eligibility", "language", "source_quality", "other"}),
	"resolved":    metadata.BoolField("Resolved", "resolved", "false"),
	"resolved_at": metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"resolved_by": metadata.NullableStringField("ResolvedBy", "resolved_by"),
	"severity":    metadata.EnumField("Severity", "severity", []string{"info", "warning", "blocker"}),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":  metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":  metadata.StringField("UpdatedBy", "updated_by", ""),
})
