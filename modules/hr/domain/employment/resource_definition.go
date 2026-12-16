package employment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employments"

var ResourceDefinition = metadata.BaseResource("Employment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"confirmation_date":      metadata.NullableTimeField("ConfirmationDate", "confirmation_date"),
	"contract_end_date":      metadata.NullableTimeField("ContractEndDate", "contract_end_date"),
	"contract_start_date":    metadata.NullableTimeField("ContractStartDate", "contract_start_date"),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_id":            metadata.UUIDField("EmployeeID", "employee_id", false),
	"employee_number":        metadata.StringField("EmployeeNumber", "employee_number", ""),
	"employment_status_id":   metadata.UUIDField("EmploymentStatusID", "employment_status_id", false),
	"employment_type_id":     metadata.UUIDField("EmploymentTypeID", "employment_type_id", true),
	"hire_date":              metadata.TimeField("HireDate", "hire_date"),
	"is_rehire":              metadata.BoolField("IsRehire", "is_rehire", "false"),
	"joining_date":           metadata.TimeField("JoiningDate", "joining_date"),
	"legal_entity_id":        metadata.UUIDField("LegalEntityID", "legal_entity_id", false),
	"notice_period_unit":     metadata.NullableStringField("NoticePeriodUnit", "notice_period_unit"),
	"notice_period_value":    metadata.NullableIntField("NoticePeriodValue", "notice_period_value"),
	"original_hire_date":     metadata.NullableTimeField("OriginalHireDate", "original_hire_date"),
	"previous_employment_id": metadata.UUIDField("PreviousEmploymentID", "previous_employment_id", true),
	"retirement_date":        metadata.NullableTimeField("RetirementDate", "retirement_date"),
	"seniority_date":         metadata.NullableTimeField("SeniorityDate", "seniority_date"),
	"service_start_date":     metadata.NullableTimeField("ServiceStartDate", "service_start_date"),
	"source_reference":       metadata.NullableStringField("SourceReference", "source_reference"),
	"source_system":          metadata.NullableStringField("SourceSystem", "source_system"),
	"termination_action":     metadata.NullableStringField("TerminationAction", "termination_action"),
	"termination_date":       metadata.NullableTimeField("TerminationDate", "termination_date"),
	"termination_reason_id":  metadata.UUIDField("TerminationReasonID", "termination_reason_id", true),
	"version":                metadata.BigIntField("Version", "version", false),
	"work_relationship_id":   metadata.UUIDField("WorkRelationshipID", "work_relationship_id", false),
	"worker_type_id":         metadata.UUIDField("WorkerTypeID", "worker_type_id", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
