package posttarget

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "post_targets"

var ResourceDefinition = metadata.BaseResource("PostTarget", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"post_id":       metadata.StringField("PostID", "post_id", ""),
	"profile_id":    metadata.StringField("ProfileID", "profile_id", ""),
	"provider":      metadata.StringField("Provider", "provider", ""),
	"status":        metadata.StringField("Status", "status", ""),
	"scheduled_at":  metadata.NullableStringField("ScheduledAt", "scheduled_at"),
	"published_at":  metadata.NullableStringField("PublishedAt", "published_at"),
	"external_ref":  metadata.NullableStringField("ExternalRef", "external_ref"),
	"error_message": metadata.TextField("ErrorMessage", "error_message"),
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
})
