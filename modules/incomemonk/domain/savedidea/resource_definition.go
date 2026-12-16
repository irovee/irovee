package savedidea

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "saved_ideas"

var ResourceDefinition = metadata.BaseResource("SavedIdea", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"idea_id":           metadata.StringField("IdeaID", "idea_id", ""),
	"notes":             metadata.TextField("Notes", "notes"),
	"rejection_reason":  metadata.NullableStringField("RejectionReason", "rejection_reason"),
	"remind_at":         metadata.NullableTimeField("RemindAt", "remind_at"),
	"status":            metadata.EnumField("Status", "status", []string{"interested", "researching", "started", "paused", "completed", "rejected"}),
	"usefulness_rating": metadata.IntField("UsefulnessRating", "usefulness_rating", "0"),
	"user_id":           metadata.StringField("UserID", "user_id", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
})
