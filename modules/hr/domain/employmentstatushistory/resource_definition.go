package employmentstatushistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employment_status_histories"

var ResourceDefinition = metadata.BaseResource("EmploymentStatusHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"comments":       metadata.TextField("Comments", "comments"),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employment_id":  metadata.UUIDField("EmploymentID", "employment_id", false),
	"reason_id":      metadata.UUIDField("ReasonID", "reason_id", true),
	"status_id":      metadata.UUIDField("StatusID", "status_id", false),
	"transaction_id": metadata.UUIDField("TransactionID", "transaction_id", true),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
