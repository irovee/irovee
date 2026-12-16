package testsection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "test_sections"

var ResourceDefinition = metadata.BaseResource("TestSection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"description":      metadata.TextField("Description", "description"),
	"display_order":    metadata.IntField("DisplayOrder", "display_order", "0"),
	"duration_seconds": metadata.IntField("DurationSeconds", "duration_seconds", "0"),
	"question_count":   metadata.IntField("QuestionCount", "question_count", "0"),
	"question_ids":     metadata.JSONField("QuestionIds", "question_ids"),
	"score_weight":     metadata.FloatField("ScoreWeight", "score_weight", false),
	"selection_rules":  metadata.JSONField("SelectionRules", "selection_rules"),
	"test_id":          metadata.StringField("TestID", "test_id", ""),
	"title":            metadata.StringField("Title", "title", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
