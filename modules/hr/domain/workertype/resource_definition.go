package workertype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "worker_types"

var ResourceDefinition = metadata.BaseResource("WorkerType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                           metadata.LegacyTenantField(false),
	"allow_manager_assignment":            metadata.BoolField("AllowManagerAssignment", "allow_manager_assignment", "true"),
	"allow_multiple_active_relationships": metadata.BoolField("AllowMultipleActiveRelationships", "allow_multiple_active_relationships", "false"),
	"allow_position_assignment":           metadata.BoolField("AllowPositionAssignment", "allow_position_assignment", "true"),
	"code":                                metadata.StringField("Code", "code", ""),
	"creates_employment_record":           metadata.BoolField("CreatesEmploymentRecord", "creates_employment_record", "true"),
	"description":                         metadata.TextField("Description", "description"),
	"display_order":                       metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":                      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"eligible_for_attendance":             metadata.BoolField("EligibleForAttendance", "eligible_for_attendance", "true"),
	"eligible_for_benefits":               metadata.BoolField("EligibleForBenefits", "eligible_for_benefits", "true"),
	"eligible_for_learning":               metadata.BoolField("EligibleForLearning", "eligible_for_learning", "true"),
	"eligible_for_leave":                  metadata.BoolField("EligibleForLeave", "eligible_for_leave", "true"),
	"eligible_for_payroll":                metadata.BoolField("EligibleForPayroll", "eligible_for_payroll", "true"),
	"eligible_for_performance":            metadata.BoolField("EligibleForPerformance", "eligible_for_performance", "true"),
	"name":                                metadata.StringField("Name", "name", ""),
	"requires_contract":                   metadata.BoolField("RequiresContract", "requires_contract", "false"),
	"requires_employee_number":            metadata.BoolField("RequiresEmployeeNumber", "requires_employee_number", "true"),
	"requires_end_date":                   metadata.BoolField("RequiresEndDate", "requires_end_date", "false"),
	"requires_legal_entity":               metadata.BoolField("RequiresLegalEntity", "requires_legal_entity", "true"),
	"requires_vendor":                     metadata.BoolField("RequiresVendor", "requires_vendor", "false"),
	"status":                              metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"system_category":                     metadata.EnumField("SystemCategory", "system_category", []string{"employee", "contingent_worker", "contractor", "consultant", "agency_worker", "volunteer", "non_employee", "other"}),
	"created_by":                          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
