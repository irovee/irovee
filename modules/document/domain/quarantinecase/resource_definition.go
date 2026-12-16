package quarantinecase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quarantine_cases"

var ResourceDefinition = metadata.BaseResource("QuarantineCase", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"blob_id":               metadata.UUIDField("BlobID", "blob_id", false),
	"reason_code":           metadata.StringField("ReasonCode", "reason_code", ""),
	"opened_at":             metadata.TimeField("OpenedAt", "opened_at"),
	"workflow_instance_ref": metadata.NullableStringField("WorkflowInstanceRef", "workflow_instance_ref"),
	"resolved_at":           metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"resolution_code":       metadata.NullableStringField("ResolutionCode", "resolution_code"),
	"released_by":           metadata.UUIDField("ReleasedBy", "released_by", true),
	"status":                metadata.StringField("Status", "status", ""),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
})
