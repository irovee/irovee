package incident

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "incidents"

var ResourceDefinition = metadata.BaseResource("Incident", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"camera_event_id": metadata.UUIDField("CameraEventID", "camera_event_id", true),
	"campus_id":       metadata.UUIDField("CampusID", "campus_id", true),
	"category_id":     metadata.UUIDField("CategoryID", "category_id", true),
	"description":     metadata.TextField("Description", "description"),
	"gps_position_id": metadata.UUIDField("GpsPositionID", "gps_position_id", true),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
	"school_id":       metadata.UUIDField("SchoolID", "school_id", false),
	"severity":        metadata.EnumField("Severity", "severity", []string{"LOW", "MEDIUM", "HIGH", "CRITICAL"}),
	"status":          metadata.EnumField("Status", "status", []string{"OPEN", "INVESTIGATING", "RESOLVED", "CLOSED"}),
	"student_id":      metadata.UUIDField("StudentID", "student_id", true),
	"version":         metadata.BigIntField("Version", "version", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
