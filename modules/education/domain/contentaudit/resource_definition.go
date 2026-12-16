package contentaudit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "content_audits"

var ResourceDefinition = metadata.BaseResource("ContentAudit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"action":        metadata.EnumField("Action", "action", []string{"submit-review", "request-changes", "approve", "reject", "publish", "archive", "retire"}),
	"actor_id":      metadata.StringField("ActorID", "actor_id", ""),
	"content_id":    metadata.StringField("ContentID", "content_id", ""),
	"content_type":  metadata.EnumField("ContentType", "content_type", []string{"tutorial", "question", "test", "interview_pack", "mock_interview", "learning_path"}),
	"from_status":   metadata.NullableStringField("FromStatus", "from_status"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"reason":        metadata.TextField("Reason", "reason"),
	"to_status":     metadata.EnumField("ToStatus", "to_status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"version_id":    metadata.NullableStringField("VersionID", "version_id"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
