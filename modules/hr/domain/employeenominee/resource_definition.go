package employeenominee

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_nominees"

var ResourceDefinition = metadata.BaseResource("EmployeeNominee", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"allocation_percentage": metadata.NumericField("AllocationPercentage", "allocation_percentage", false),
	"date_of_birth":         metadata.NullableTimeField("DateOfBirth", "date_of_birth"),
	"dependent_id":          metadata.UUIDField("DependentID", "dependent_id", true),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_id":           metadata.UUIDField("EmployeeID", "employee_id", false),
	"nomination_type_id":    metadata.UUIDField("NominationTypeID", "nomination_type_id", false),
	"nominee_name":          metadata.StringField("NomineeName", "nominee_name", ""),
	"relationship_type_id":  metadata.UUIDField("RelationshipTypeID", "relationship_type_id", true),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
