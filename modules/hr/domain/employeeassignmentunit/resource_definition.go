package employeeassignmentunit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_assignment_units"

var ResourceDefinition = metadata.BaseResource("EmployeeAssignmentUnit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_assignment_id": metadata.UUIDField("EmployeeAssignmentID", "employee_assignment_id", false),
	"is_primary":             metadata.BoolField("IsPrimary", "is_primary", "false"),
	"organization_unit_id":   metadata.UUIDField("OrganizationUnitID", "organization_unit_id", false),
	"relationship_type":      metadata.EnumField("RelationshipType", "relationship_type", []string{"PRIMARY", "ADDITIONAL", "MATRIX", "SERVES", "OPERATES_AT", "SUPPORTED_BY"}),
	"status":                 metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"unit_category":          metadata.EnumField("UnitCategory", "unit_category", []string{"BUSINESS_UNIT", "DIVISION", "DEPARTMENT", "BRANCH", "COST_CENTER", "PROJECT", "WAREHOUSE", "SHARED_SERVICE", "OTHER"}),
	"version":                metadata.BigIntField("Version", "version", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
