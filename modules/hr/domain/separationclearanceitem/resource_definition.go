package separationclearanceitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "separation_clearance_items"

var ResourceDefinition = metadata.BaseResource("SeparationClearanceItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"clearance_type_id":          metadata.UUIDField("ClearanceTypeID", "clearance_type_id", false),
	"comments":                   metadata.TextField("Comments", "comments"),
	"completed_at":               metadata.NullableTimeField("CompletedAt", "completed_at"),
	"completed_by":               metadata.UUIDField("CompletedBy", "completed_by", true),
	"due_date":                   metadata.NullableTimeField("DueDate", "due_date"),
	"employee_separation_id":     metadata.UUIDField("EmployeeSeparationID", "employee_separation_id", false),
	"is_blocking":                metadata.BoolField("IsBlocking", "is_blocking", "true"),
	"is_mandatory":               metadata.BoolField("IsMandatory", "is_mandatory", "true"),
	"owner_employee_id":          metadata.UUIDField("OwnerEmployeeID", "owner_employee_id", true),
	"owner_organization_unit_id": metadata.UUIDField("OwnerOrganizationUnitID", "owner_organization_unit_id", true),
	"policy_snapshot":            metadata.JSONField("PolicySnapshot", "policy_snapshot"),
	"source_entity_id":           metadata.UUIDField("SourceEntityID", "source_entity_id", true),
	"source_entity_type":         metadata.NullableStringField("SourceEntityType", "source_entity_type"),
	"source_module":              metadata.NullableStringField("SourceModule", "source_module"),
	"status":                     metadata.EnumField("Status", "status", []string{"PENDING", "IN_PROGRESS", "BLOCKED", "COMPLETED", "WAIVED"}),
	"validation_reference":       metadata.NullableStringField("ValidationReference", "validation_reference"),
	"validation_status":          metadata.EnumField("ValidationStatus", "validation_status", []string{"NOT_REQUIRED", "PENDING", "VALID", "INVALID"}),
	"waived_at":                  metadata.NullableTimeField("WaivedAt", "waived_at"),
	"waived_by":                  metadata.UUIDField("WaivedBy", "waived_by", true),
	"waiver_reason":              metadata.TextField("WaiverReason", "waiver_reason"),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
