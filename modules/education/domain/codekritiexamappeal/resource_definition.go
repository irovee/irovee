package codekritiexamappeal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_appeals"

var ResourceDefinition = metadata.BaseResource("CodekritiExamAppeal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"evidence_refs": metadata.JSONField("EvidenceRefs", "evidence_refs"),
	"reason":        metadata.TextField("Reason", "reason"),
	"resolution":    metadata.TextField("Resolution", "resolution"),
	"resolved_at":   metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"resolved_by":   metadata.NullableStringField("ResolvedBy", "resolved_by"),
	"result_id":     metadata.StringField("ResultID", "result_id", ""),
	"status":        metadata.EnumField("Status", "status", []string{"submitted", "under_review", "evidence_requested", "upheld", "rejected", "withdrawn"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
