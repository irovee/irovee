package assignmentunit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assignment_units"

var ResourceDefinition = metadata.BaseResource("AssignmentUnit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"assignment_id":       metadata.StringField("AssignmentID", "assignment_id", ""),
	"translation_unit_id": metadata.StringField("TranslationUnitID", "translation_unit_id", ""),
	"sequence":            metadata.IntField("Sequence", "sequence", "0"),
	"word_count":          metadata.IntField("WordCount", "word_count", "0"),
	"weighted_word_count": metadata.IntField("WeightedWordCount", "weighted_word_count", "0"),
	"status":              metadata.StringField("Status", "status", ""),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
})
