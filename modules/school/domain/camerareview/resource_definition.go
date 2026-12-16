package camerareview

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "camera_reviews"

var ResourceDefinition = metadata.BaseResource("CameraReview", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"camera_event_id": metadata.UUIDField("CameraEventID", "camera_event_id", false),
	"decision":        metadata.EnumField("Decision", "decision", []string{"CONFIRMED", "DISMISSED", "ESCALATED", "REDACT"}),
	"notes":           metadata.TextField("Notes", "notes"),
	"reviewed_at":     metadata.TimeField("ReviewedAt", "reviewed_at"),
	"reviewed_by":     metadata.UUIDField("ReviewedBy", "reviewed_by", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
