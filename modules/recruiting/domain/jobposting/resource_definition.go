package jobposting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "job_postings"

var ResourceDefinition = metadata.BaseResource("JobPosting", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"channel":        metadata.EnumField("Channel", "channel", []string{"career_site", "referral", "agency", "job_board", "internal"}),
	"description":    metadata.TextField("Description", "description"),
	"expires_at":     metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"metadata_json":  metadata.JSONField("MetadataJson", "metadata_json"),
	"published_at":   metadata.NullableTimeField("PublishedAt", "published_at"),
	"requisition_id": metadata.StringField("RequisitionID", "requisition_id", ""),
	"slug":           metadata.StringField("Slug", "slug", ""),
	"status":         metadata.EnumField("Status", "status", []string{"draft", "published", "paused", "closed", "archived"}),
	"title":          metadata.StringField("Title", "title", ""),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
