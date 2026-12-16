package handoff

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "handoffs"

var ResourceDefinition = metadata.BaseResource("Handoff", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"case_id":           metadata.UUIDField("CaseID", "case_id", false),
	"target_module":     metadata.StringField("TargetModule", "target_module", ""),
	"target_queue_ref":  metadata.NullableStringField("TargetQueueRef", "target_queue_ref"),
	"reason_code":       metadata.StringField("ReasonCode", "reason_code", ""),
	"status":            metadata.StringField("Status", "status", ""),
	"external_work_ref": metadata.NullableStringField("ExternalWorkRef", "external_work_ref"),
	"version":           metadata.BigIntField("Version", "version", false),
})
