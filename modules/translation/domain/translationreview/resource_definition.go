package translationreview

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translation_reviews"

var ResourceDefinition = metadata.BaseResource("TranslationReview", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"translation_unit_id":  metadata.StringField("TranslationUnitID", "translation_unit_id", ""),
	"revision_id":          metadata.StringField("RevisionID", "revision_id", ""),
	"review_type":          metadata.StringField("ReviewType", "review_type", ""),
	"reviewer_id":          metadata.StringField("ReviewerID", "reviewer_id", ""),
	"decision":             metadata.StringField("Decision", "decision", ""),
	"score":                metadata.NullableIntField("Score", "score"),
	"comments_document_id": metadata.NullableStringField("CommentsDocumentID", "comments_document_id"),
	"reviewed_at":          metadata.TimeField("ReviewedAt", "reviewed_at"),
})
