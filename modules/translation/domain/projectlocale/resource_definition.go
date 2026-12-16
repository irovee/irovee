package projectlocale

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "project_locales"

var ResourceDefinition = metadata.BaseResource("ProjectLocale", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"project_id":                  metadata.StringField("ProjectID", "project_id", ""),
	"locale_id":                   metadata.StringField("LocaleID", "locale_id", ""),
	"workflow_profile_id":         metadata.NullableStringField("WorkflowProfileID", "workflow_profile_id"),
	"vendor_assignment_policy_id": metadata.NullableStringField("VendorAssignmentPolicyID", "vendor_assignment_policy_id"),
	"due_date_policy_id":          metadata.NullableStringField("DueDatePolicyID", "due_date_policy_id"),
	"enabled":                     metadata.BoolField("Enabled", "enabled", "true"),
	"status":                      metadata.StringField("Status", "status", ""),
	"created_by":                  metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                  metadata.StringField("UpdatedBy", "updated_by", ""),
})
