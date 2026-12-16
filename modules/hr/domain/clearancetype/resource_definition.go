package clearancetype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "clearance_types"

var ResourceDefinition = metadata.BaseResource("ClearanceType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                          metadata.LegacyTenantField(false),
	"allows_manual_completion":           metadata.BoolField("AllowsManualCompletion", "allows_manual_completion", "true"),
	"allows_waiver":                      metadata.BoolField("AllowsWaiver", "allows_waiver", "false"),
	"auto_complete_on_source_event":      metadata.BoolField("AutoCompleteOnSourceEvent", "auto_complete_on_source_event", "false"),
	"code":                               metadata.StringField("Code", "code", ""),
	"completion_source":                  metadata.EnumField("CompletionSource", "completion_source", []string{"MANUAL", "ASSET_MODULE", "IAM_MODULE", "FINANCE_MODULE", "PAYROLL_MODULE", "EXPENSE_MODULE", "EXTERNAL_INTEGRATION"}),
	"default_due_offset_days":            metadata.NullableIntField("DefaultDueOffsetDays", "default_due_offset_days"),
	"default_owner_organization_unit_id": metadata.UUIDField("DefaultOwnerOrganizationUnitID", "default_owner_organization_unit_id", true),
	"default_owner_role_id":              metadata.UUIDField("DefaultOwnerRoleID", "default_owner_role_id", true),
	"default_owner_type":                 metadata.EnumField("DefaultOwnerType", "default_owner_type", []string{"ROLE", "ORGANIZATION_UNIT", "EMPLOYEE_MANAGER", "NAMED_EMPLOYEE", "SOURCE_MODULE"}),
	"description":                        metadata.TextField("Description", "description"),
	"display_order":                      metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":                     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"external_entity_type":               metadata.NullableStringField("ExternalEntityType", "external_entity_type"),
	"is_blocking_by_default":             metadata.BoolField("IsBlockingByDefault", "is_blocking_by_default", "true"),
	"is_mandatory_by_default":            metadata.BoolField("IsMandatoryByDefault", "is_mandatory_by_default", "true"),
	"name":                               metadata.StringField("Name", "name", ""),
	"owner_module":                       metadata.EnumField("OwnerModule", "owner_module", []string{"HR", "MANAGER", "IT", "IAM", "ASSET", "FINANCE", "PAYROLL", "EXPENSE", "FACILITIES", "LEGAL", "SECURITY", "ADMIN"}),
	"requires_approval":                  metadata.BoolField("RequiresApproval", "requires_approval", "false"),
	"requires_attachment":                metadata.BoolField("RequiresAttachment", "requires_attachment", "false"),
	"requires_comments":                  metadata.BoolField("RequiresComments", "requires_comments", "false"),
	"status":                             metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"created_by":                         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
