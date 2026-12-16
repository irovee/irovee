package tenantdeletionrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_deletion_requests"

var ResourceDefinition = metadata.BaseResource("TenantDeletionRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"app_id":      metadata.UUIDField("AppID", "app_id", false),
	"target_kind": metadata.TextField("TargetKind", "target_kind"),
	// legacy: carried-over tenant_name (descriptor/reference, not a scope discriminator).
	"tenant_name": metadata.LegacyCarried(metadata.TextField("TenantName", "tenant_name")),
	// legacy: carried-over tenant_slug (descriptor/reference, not a scope discriminator).
	"tenant_slug":      metadata.LegacyCarried(metadata.TextField("TenantSlug", "tenant_slug")),
	"status":           metadata.TextField("Status", "status"),
	"retention_days":   metadata.IntField("RetentionDays", "retention_days", ""),
	"requested_at":     metadata.TimeField("RequestedAt", "requested_at"),
	"purge_after":      metadata.TimeField("PurgeAfter", "purge_after"),
	"purge_started_at": metadata.NullableTimeField("PurgeStartedAt", "purge_started_at"),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
	"restored_at":      metadata.NullableTimeField("RestoredAt", "restored_at"),
	"requested_by":     metadata.TextField("RequestedBy", "requested_by"),
	"reason":           metadata.TextField("Reason", "reason"),
	"last_error":       metadata.TextField("LastError", "last_error"),
})
