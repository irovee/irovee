package codekritiexamwindow

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_windows"

var ResourceDefinition = metadata.BaseResource("CodekritiExamWindow", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"access_policy": metadata.JSONField("AccessPolicy", "access_policy"),
	"capacity":      metadata.IntField("Capacity", "capacity", "0"),
	"closes_at":     metadata.TimeField("ClosesAt", "closes_at"),
	"exam_id":       metadata.StringField("ExamID", "exam_id", ""),
	"name":          metadata.StringField("Name", "name", ""),
	"opens_at":      metadata.TimeField("OpensAt", "opens_at"),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "scheduled", "open", "paused", "closed", "cancelled"}),
	"timezone":      metadata.StringField("Timezone", "timezone", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
