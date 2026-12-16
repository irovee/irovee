package trialscorecache

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trial_score_cache"

var ResourceDefinition = metadata.BaseResource("TrialScoreCache", TableName, map[string]metadata.FieldDefinition{
	"key":   metadata.NullableStringField("Key", "key"),
	"total": metadata.IntField("Total", "total", "0"),
	"rows":  metadata.JSONField("Rows", "rows"),
})
