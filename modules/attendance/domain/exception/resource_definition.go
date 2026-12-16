package exception

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exceptions"

var ResourceDefinition = metadata.BaseResource("Exception", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"assigned_to":       metadata.NullableStringField("AssignedTo", "assigned_to"),
	"attendance_day_id": metadata.StringField("AttendanceDayID", "attendance_day_id", ""),
	"details_json":      metadata.JSONField("DetailsJson", "details_json"),
	"detected_at":       metadata.TimeField("DetectedAt", "detected_at"),
	"exception_type":    metadata.EnumField("ExceptionType", "exception_type", []string{"missing_check_in", "missing_check_out", "late_arrival", "early_departure", "insufficient_hours", "excessive_hours", "duplicate_event", "location_mismatch", "untrusted_device", "policy_conflict"}),
	"person_id":         metadata.StringField("PersonID", "person_id", ""),
	"resolution":        metadata.TextField("Resolution", "resolution"),
	"resolved_at":       metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"severity":          metadata.EnumField("Severity", "severity", []string{"info", "warning", "critical"}),
	"status":            metadata.EnumField("Status", "status", []string{"open", "in_review", "resolved", "dismissed", "expired"}),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
