package separationreason

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "separation_reasons"

var ResourceDefinition = metadata.BaseResource("SeparationReason", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"allow_rehire_override":         metadata.BoolField("AllowRehireOverride", "allow_rehire_override", "true"),
	"code":                          metadata.StringField("Code", "code", ""),
	"default_rehire_eligibility_id": metadata.UUIDField("DefaultRehireEligibilityID", "default_rehire_eligibility_id", true),
	"description":                   metadata.TextField("Description", "description"),
	"display_order":                 metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":                metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                  metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_selectable":           metadata.BoolField("EmployeeSelectable", "employee_selectable", "false"),
	"hr_only":                       metadata.BoolField("HrOnly", "hr_only", "false"),
	"hr_selectable":                 metadata.BoolField("HrSelectable", "hr_selectable", "true"),
	"is_sensitive":                  metadata.BoolField("IsSensitive", "is_sensitive", "false"),
	"manager_selectable":            metadata.BoolField("ManagerSelectable", "manager_selectable", "false"),
	"name":                          metadata.StringField("Name", "name", ""),
	"parent_reason_id":              metadata.UUIDField("ParentReasonID", "parent_reason_id", true),
	"reporting_category":            metadata.NullableStringField("ReportingCategory", "reporting_category"),
	"requires_comments":             metadata.BoolField("RequiresComments", "requires_comments", "false"),
	"requires_document":             metadata.BoolField("RequiresDocument", "requires_document", "false"),
	"requires_investigation":        metadata.BoolField("RequiresInvestigation", "requires_investigation", "false"),
	"separation_type_id":            metadata.UUIDField("SeparationTypeID", "separation_type_id", false),
	"status":                        metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"created_by":                    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
