package operationevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "operation_evidence"

var ResourceDefinition = metadata.BaseResource("OperationEvidence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"cure_started_at": metadata.NullableTimeField("CureStartedAt", "cure_started_at"),
	"description":     metadata.TextField("Description", "description"),
	"name":            metadata.StringField("Name", "name", ""),
	"operation_code":  metadata.StringField("OperationCode", "operation_code", ""),
	"photo_ref":       metadata.NullableStringField("PhotoRef", "photo_ref"),
	"qc_ref":          metadata.NullableStringField("QcRef", "qc_ref"),
	"seq":             metadata.IntField("Seq", "seq", "0"),
	"status":          metadata.EnumField("Status", "status", []string{"reported", "accepted", "rejected"}),
	"torque_nm":       metadata.NumericField("TorqueNm", "torque_nm", true),
	"work_order_id":   metadata.UUIDField("WorkOrderID", "work_order_id", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
