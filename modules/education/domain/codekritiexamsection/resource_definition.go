package codekritiexamsection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_sections"

var ResourceDefinition = metadata.BaseResource("CodekritiExamSection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"display_order":     metadata.IntField("DisplayOrder", "display_order", ""),
	"duration_seconds":  metadata.IntField("DurationSeconds", "duration_seconds", "0"),
	"exam_id":           metadata.StringField("ExamID", "exam_id", ""),
	"instructions":      metadata.JSONField("Instructions", "instructions"),
	"name":              metadata.StringField("Name", "name", ""),
	"navigation_policy": metadata.JSONField("NavigationPolicy", "navigation_policy"),
	"scoring_policy":    metadata.JSONField("ScoringPolicy", "scoring_policy"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
})
