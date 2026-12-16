package idearecommendationevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idea_recommendation_events"

var ResourceDefinition = metadata.BaseResource("IdeaRecommendationEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"user_id":               metadata.TextField("UserID", "user_id"),
	"idea_id":               metadata.TextField("IdeaID", "idea_id"),
	"reason_code":           metadata.TextField("ReasonCode", "reason_code"),
	"rank":                  metadata.IntField("Rank", "rank", ""),
	"profile_snapshot_hash": metadata.TextField("ProfileSnapshotHash", "profile_snapshot_hash"),
})
