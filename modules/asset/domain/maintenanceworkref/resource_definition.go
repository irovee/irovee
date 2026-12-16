package maintenanceworkref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "maintenance_work_refs"

var ResourceDefinition = metadata.BaseResource("MaintenanceWorkRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"version_no":              metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"request_id":              metadata.UUIDField("RequestID", "request_id", false),
	"work_order_ref":          metadata.StringField("WorkOrderRef", "work_order_ref", ""),
	"work_status":             metadata.EnumField("WorkStatus", "work_status", []string{"accepted", "in_progress", "completed", "failed"}),
	"started_at":              metadata.NullableTimeField("StartedAt", "started_at"),
	"completed_at":            metadata.NullableTimeField("CompletedAt", "completed_at"),
	"completion_evidence_ref": metadata.NullableStringField("CompletionEvidenceRef", "completion_evidence_ref"),
})
