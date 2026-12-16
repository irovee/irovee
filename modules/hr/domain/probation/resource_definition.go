package probation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "probations"

var ResourceDefinition = metadata.BaseResource("Probation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"actual_end_date":     metadata.NullableTimeField("ActualEndDate", "actual_end_date"),
	"comments":            metadata.TextField("Comments", "comments"),
	"confirmation_date":   metadata.NullableTimeField("ConfirmationDate", "confirmation_date"),
	"employment_id":       metadata.UUIDField("EmploymentID", "employment_id", false),
	"extension_count":     metadata.IntField("ExtensionCount", "extension_count", "0"),
	"planned_end_date":    metadata.TimeField("PlannedEndDate", "planned_end_date"),
	"probation_status_id": metadata.UUIDField("ProbationStatusID", "probation_status_id", false),
	"start_date":          metadata.TimeField("StartDate", "start_date"),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
