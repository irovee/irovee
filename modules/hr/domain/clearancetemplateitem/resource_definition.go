package clearancetemplateitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "clearance_template_items"

var ResourceDefinition = metadata.BaseResource("ClearanceTemplateItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"clearance_template_id":      metadata.UUIDField("ClearanceTemplateID", "clearance_template_id", false),
	"clearance_type_id":          metadata.UUIDField("ClearanceTypeID", "clearance_type_id", false),
	"completion_source":          metadata.EnumField("CompletionSource", "completion_source", []string{"MANUAL", "ASSET_MODULE", "IAM_MODULE", "FINANCE_MODULE", "PAYROLL_MODULE", "EXPENSE_MODULE", "EXTERNAL_INTEGRATION"}),
	"condition_expression":       metadata.TextField("ConditionExpression", "condition_expression"),
	"due_offset_days":            metadata.IntField("DueOffsetDays", "due_offset_days", "0"),
	"is_blocking":                metadata.BoolField("IsBlocking", "is_blocking", "true"),
	"is_mandatory":               metadata.BoolField("IsMandatory", "is_mandatory", "true"),
	"owner_employee_id":          metadata.UUIDField("OwnerEmployeeID", "owner_employee_id", true),
	"owner_organization_unit_id": metadata.UUIDField("OwnerOrganizationUnitID", "owner_organization_unit_id", true),
	"owner_role_id":              metadata.UUIDField("OwnerRoleID", "owner_role_id", true),
	"owner_type":                 metadata.EnumField("OwnerType", "owner_type", []string{"ROLE", "ORGANIZATION_UNIT", "EMPLOYEE_MANAGER", "NAMED_EMPLOYEE", "SOURCE_MODULE"}),
	"requires_approval":          metadata.BoolField("RequiresApproval", "requires_approval", "false"),
	"sort_order":                 metadata.IntField("SortOrder", "sort_order", "0"),
	"source_entity_type":         metadata.NullableStringField("SourceEntityType", "source_entity_type"),
	"source_module":              metadata.NullableStringField("SourceModule", "source_module"),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
