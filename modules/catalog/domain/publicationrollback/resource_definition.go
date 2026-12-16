package publicationrollback

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "publication_rollbacks"

var ResourceDefinition = metadata.BaseResource("PublicationRollback", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"channel_projection_id": metadata.UUIDField("ChannelProjectionID", "channel_projection_id", false),
	"completed_at":          metadata.TimeField("CompletedAt", "completed_at"),
	"content_hash":          metadata.StringField("ContentHash", "content_hash", ""),
	"from_manifest_id":      metadata.UUIDField("FromManifestID", "from_manifest_id", false),
	"legal_hold_reference":  metadata.NullableStringField("LegalHoldReference", "legal_hold_reference"),
	"reason":                metadata.TextField("Reason", "reason"),
	"retention_reference":   metadata.StringField("RetentionReference", "retention_reference", ""),
	"source_event_id":       metadata.UUIDField("SourceEventID", "source_event_id", false),
	"supersedes_record_id":  metadata.UUIDField("SupersedesRecordID", "supersedes_record_id", true),
	"to_manifest_id":        metadata.UUIDField("ToManifestID", "to_manifest_id", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
})
