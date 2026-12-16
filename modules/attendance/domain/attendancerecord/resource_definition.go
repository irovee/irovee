package attendancerecord

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "attendance_records"

var ResourceDefinition = metadata.BaseResource("AttendanceRecord", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"code":                 metadata.StringField("Code", "code", ""),
	"description":          metadata.TextField("Description", "description"),
	"effective_at":         metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"metadata_json":        metadata.JSONField("MetadataJson", "metadata_json"),
	"name":                 metadata.StringField("Name", "name", ""),
	"status":               metadata.EnumField("Status", "status", []string{"ACCEPTED", "REJECTED", "SUPERSEDED"}),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
	"device_id":            metadata.NullableStringField("DeviceID", "device_id"),
	"event_type":           metadata.EnumField("EventType", "event_type", []string{"CHECK_IN", "CHECK_OUT", "BREAK_START", "BREAK_END", "PRESENCE", "ABSENCE", "MANUAL_ADJUSTMENT"}),
	"evidence_json":        metadata.JSONField("EvidenceJson", "evidence_json"),
	"idempotency_key":      metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"occurred_at":          metadata.TimeField("OccurredAt", "occurred_at"),
	"person_id":            metadata.StringField("PersonID", "person_id", ""),
	"source":               metadata.EnumField("Source", "source", []string{"WEB", "MOBILE", "KIOSK", "TERMINAL", "INTEGRATION", "MANUAL"}),
	"supersedes_record_id": metadata.NullableStringField("SupersedesRecordID", "supersedes_record_id"),
	"timezone_id":          metadata.StringField("TimezoneID", "timezone_id", ""),
	"utc_offset_minutes":   metadata.IntField("UtcOffsetMinutes", "utc_offset_minutes", ""),
	"employee_id":          metadata.UUIDField("EmployeeID", "employee_id", false),
})
