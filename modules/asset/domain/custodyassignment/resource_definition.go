package custodyassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custody_assignments"

var ResourceDefinition = metadata.BaseResource("CustodyAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"version_no":          metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":            metadata.UUIDField("AssetID", "asset_id", false),
	"worker_ref":          metadata.UUIDField("WorkerRef", "worker_ref", false),
	"assigned_at":         metadata.TimeField("AssignedAt", "assigned_at"),
	"released_at":         metadata.NullableTimeField("ReleasedAt", "released_at"),
	"acknowledgement_ref": metadata.NullableStringField("AcknowledgementRef", "acknowledgement_ref"),
	"reason_code":         metadata.StringField("ReasonCode", "reason_code", ""),
})
