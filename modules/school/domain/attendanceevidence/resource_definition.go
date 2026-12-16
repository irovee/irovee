package attendanceevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "attendance_evidence"

var ResourceDefinition = metadata.BaseResource("AttendanceEvidence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"attendance_record_id": metadata.UUIDField("AttendanceRecordID", "attendance_record_id", false),
	"captured_at":          metadata.TimeField("CapturedAt", "captured_at"),
	"evidence_json":        metadata.JSONField("EvidenceJson", "evidence_json"),
	"evidence_type":        metadata.EnumField("EvidenceType", "evidence_type", []string{"CAMERA", "GPS", "DEVICE", "DOCUMENT", "MANUAL_NOTE"}),
	"source_reference_id":  metadata.UUIDField("SourceReferenceID", "source_reference_id", true),
	"status":               metadata.EnumField("Status", "status", []string{"ACTIVE", "INVALIDATED", "REDACTED"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
