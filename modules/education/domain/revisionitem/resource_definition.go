package revisionitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "revision_items"

var ResourceDefinition = metadata.BaseResource("RevisionItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"learner_id":    metadata.StringField("LearnerID", "learner_id", ""),
	"content_type":  metadata.StringField("ContentType", "content_type", ""),
	"content_id":    metadata.StringField("ContentID", "content_id", ""),
	"topic_id":      metadata.NullableStringField("TopicID", "topic_id"),
	"source_type":   metadata.NullableStringField("SourceType", "source_type"),
	"source_id":     metadata.NullableStringField("SourceID", "source_id"),
	"status":        metadata.StringField("Status", "status", ""),
	"due_at":        metadata.NullableTimeField("DueAt", "due_at"),
	"snoozed_until": metadata.NullableTimeField("SnoozedUntil", "snoozed_until"),
	"completed_at":  metadata.NullableTimeField("CompletedAt", "completed_at"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
