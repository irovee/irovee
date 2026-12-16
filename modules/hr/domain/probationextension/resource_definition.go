package probationextension

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "probation_extensions"

var ResourceDefinition = metadata.BaseResource("ProbationExtension", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"approved_at":       metadata.NullableTimeField("ApprovedAt", "approved_at"),
	"approved_by":       metadata.UUIDField("ApprovedBy", "approved_by", true),
	"previous_end_date": metadata.TimeField("PreviousEndDate", "previous_end_date"),
	"probation_id":      metadata.UUIDField("ProbationID", "probation_id", false),
	"reason":            metadata.TextField("Reason", "reason"),
	"revised_end_date":  metadata.TimeField("RevisedEndDate", "revised_end_date"),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
