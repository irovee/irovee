package attendancecorrection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "attendance_corrections"

var ResourceDefinition = metadata.BaseResource("AttendanceCorrection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"attendance_record_id": metadata.UUIDField("AttendanceRecordID", "attendance_record_id", false),
	"corrected_at":         metadata.TimeField("CorrectedAt", "corrected_at"),
	"corrected_by":         metadata.UUIDField("CorrectedBy", "corrected_by", false),
	"new_status":           metadata.StringField("NewStatus", "new_status", ""),
	"previous_status":      metadata.StringField("PreviousStatus", "previous_status", ""),
	"reason":               metadata.TextField("Reason", "reason"),
	"school_id":            metadata.UUIDField("SchoolID", "school_id", false),
	"status":               metadata.EnumField("Status", "status", []string{"PENDING", "APPLIED", "REJECTED"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
