package class

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "classes"

var ResourceDefinition = metadata.BaseResource("Class", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"version_no":                  metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"class_code":                  metadata.StringField("ClassCode", "class_code", ""),
	"name":                        metadata.StringField("Name", "name", ""),
	"description":                 metadata.TextField("Description", "description"),
	"capitalization_policy_ref":   metadata.NullableStringField("CapitalizationPolicyRef", "capitalization_policy_ref"),
	"maintenance_policy_required": metadata.BoolField("MaintenancePolicyRequired", "maintenance_policy_required", "false"),
	"status":                      metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
})
