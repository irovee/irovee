package satisfactionresponse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "satisfaction_responses"

var ResourceDefinition = metadata.BaseResource("SatisfactionResponse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"survey_id":    metadata.UUIDField("SurveyID", "survey_id", false),
	"score":        metadata.IntField("Score", "score", ""),
	"comment_text": metadata.TextField("CommentText", "comment_text"),
	"submitted_at": metadata.TimeField("SubmittedAt", "submitted_at"),
	"version":      metadata.BigIntField("Version", "version", false),
})
