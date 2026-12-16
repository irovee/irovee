package employmentactiontype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employment_action_types"

var ResourceDefinition = metadata.BaseResource("EmploymentActionType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"allowed_field_changes_json":   metadata.JSONField("AllowedFieldChangesJson", "allowed_field_changes_json"),
	"closes_previous_slice":        metadata.BoolField("ClosesPreviousSlice", "closes_previous_slice", "true"),
	"code":                         metadata.StringField("Code", "code", ""),
	"creates_new_assignment_slice": metadata.BoolField("CreatesNewAssignmentSlice", "creates_new_assignment_slice", "true"),
	"description":                  metadata.TextField("Description", "description"),
	"display_order":                metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":               metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                 metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"name":                         metadata.StringField("Name", "name", ""),
	"requires_approval":            metadata.BoolField("RequiresApproval", "requires_approval", "true"),
	"requires_comments":            metadata.BoolField("RequiresComments", "requires_comments", "false"),
	"requires_reason":              metadata.BoolField("RequiresReason", "requires_reason", "true"),
	"status":                       metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"system_category":              metadata.EnumField("SystemCategory", "system_category", []string{"TRANSFER", "LEGAL_ENTITY_TRANSFER", "PROMOTION", "DEMOTION", "ORGANIZATION_CHANGE", "LOCATION_CHANGE", "MANAGER_CHANGE", "POSITION_CHANGE", "JOB_CHANGE", "GRADE_CHANGE", "EMPLOYMENT_TYPE_CHANGE", "WORKER_TYPE_CHANGE", "SECONDMENT", "CORRECTION"}),
	"version":                      metadata.BigIntField("Version", "version", false),
	"workflow_key":                 metadata.NullableStringField("WorkflowKey", "workflow_key"),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
