package ideareview

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idea_reviews"

var ResourceDefinition = metadata.BaseResource("IdeaReview", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"content_version":    metadata.IntField("ContentVersion", "content_version", ""),
	"idea_id":            metadata.StringField("IdeaID", "idea_id", ""),
	"next_review_due_at": metadata.NullableTimeField("NextReviewDueAt", "next_review_due_at"),
	"notes":              metadata.TextField("Notes", "notes"),
	"review_type":        metadata.EnumField("ReviewType", "review_type", []string{"editorial", "compliance", "source", "seo"}),
	"reviewed_at":        metadata.NullableTimeField("ReviewedAt", "reviewed_at"),
	"reviewer_id":        metadata.NullableStringField("ReviewerID", "reviewer_id"),
	"status":             metadata.EnumField("Status", "status", []string{"pending", "passed", "failed", "changes_requested", "waived"}),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
