package cameraevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "camera_events"

var ResourceDefinition = metadata.BaseResource("CameraEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"camera_id":              metadata.UUIDField("CameraID", "camera_id", false),
	"captured_at":            metadata.TimeField("CapturedAt", "captured_at"),
	"confidence":             metadata.NumericField("Confidence", "confidence", true),
	"consent_basis":          metadata.NullableStringField("ConsentBasis", "consent_basis"),
	"event_type":             metadata.EnumField("EventType", "event_type", []string{"MOTION", "PERSON", "FACE_MATCH", "SAFETY", "MANUAL"}),
	"media_file_id":          metadata.UUIDField("MediaFileID", "media_file_id", true),
	"privacy_classification": metadata.EnumField("PrivacyClassification", "privacy_classification", []string{"INTERNAL", "RESTRICTED", "RESTRICTED_CHILD_DATA"}),
	"redaction_status":       metadata.EnumField("RedactionStatus", "redaction_status", []string{"PENDING", "NOT_REQUIRED", "REDACTED", "FAILED"}),
	"retention_until":        metadata.TimeField("RetentionUntil", "retention_until"),
	"status":                 metadata.EnumField("Status", "status", []string{"NEW", "REVIEWED", "DISMISSED", "RETAINED", "DELETED"}),
	"student_id":             metadata.UUIDField("StudentID", "student_id", true),
	"version":                metadata.BigIntField("Version", "version", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
