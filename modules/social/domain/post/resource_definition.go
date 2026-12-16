package post

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "posts"

var ResourceDefinition = metadata.BaseResource("Post", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"campaign_id":       metadata.NullableStringField("CampaignID", "campaign_id"),
	"author_ref":        metadata.NullableStringField("AuthorRef", "author_ref"),
	"title":             metadata.NullableStringField("Title", "title"),
	"body":              metadata.TextField("Body", "body"),
	"link_url":          metadata.NullableStringField("LinkUrl", "link_url"),
	"media_json":        metadata.JSONField("MediaJson", "media_json"),
	"status":            metadata.StringField("Status", "status", ""),
	"scheduled_at":      metadata.NullableStringField("ScheduledAt", "scheduled_at"),
	"published_at":      metadata.NullableStringField("PublishedAt", "published_at"),
	"external_post_ref": metadata.NullableStringField("ExternalPostRef", "external_post_ref"),
	"metadata":          metadata.JSONField("Metadata", "metadata"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
})
