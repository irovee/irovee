package employeeworkrelationship

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_work_relationships"

var ResourceDefinition = metadata.BaseResource("EmployeeWorkRelationship", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"employee_id":          metadata.UUIDField("EmployeeID", "employee_id", false),
	"end_date":             metadata.NullableTimeField("EndDate", "end_date"),
	"legal_entity_id":      metadata.UUIDField("LegalEntityID", "legal_entity_id", false),
	"relationship_type_id": metadata.UUIDField("RelationshipTypeID", "relationship_type_id", false),
	"start_date":           metadata.TimeField("StartDate", "start_date"),
	"status":               metadata.EnumField("Status", "status", []string{"ENDED", "DRAFT", "ACTIVE", "SUSPENDED", "CANCELLED"}),
	"version":              metadata.BigIntField("Version", "version", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
