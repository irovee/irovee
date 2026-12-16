package egovpublicationchanneljob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_publication_channel_jobs"

var ResourceDefinition = metadata.BaseResource("EgovPublicationChannelJob", TableName, map[string]metadata.FieldDefinition{
	"package_id":       metadata.UUIDField("PackageID", "package_id", false),
	"channel_kind":     metadata.EnumField("ChannelKind", "channel_kind", []string{"SITE", "SOCIAL"}),
	"channel_ref":      metadata.TextField("ChannelRef", "channel_ref"),
	"base_job_ref":     metadata.TextField("BaseJobRef", "base_job_ref"),
	"owner_job_ref":    metadata.TextField("OwnerJobRef", "owner_job_ref"),
	"owner_post_ref":   metadata.TextField("OwnerPostRef", "owner_post_ref"),
	"requested_at":     metadata.TimeField("RequestedAt", "requested_at"),
	"last_observed_at": metadata.NullableTimeField("LastObservedAt", "last_observed_at"),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
	"observed_status":  metadata.EnumField("ObservedStatus", "observed_status", []string{"REQUESTED", "OWNER_ACCEPTED", "PUBLISHED", "FAILED", "UNKNOWN", "CORRECTED", "TAKEN_DOWN"}),
	"last_error_code":  metadata.TextField("LastErrorCode", "last_error_code"),
	"row_version":      metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":       metadata.TextField("CreatedBy", "created_by"),
	"updated_by":       metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":        metadata.LegacyTenantField(false),
})
