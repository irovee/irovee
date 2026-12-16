package datasharingpolicydefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "data_sharing_policy_definitions"

var ResourceDefinition = metadata.BaseResource("DataSharingPolicyDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"allowed_permissions": metadata.JSONField("AllowedPermissions", "allowed_permissions"),
	"code":                metadata.StringField("Code", "code", ""),
	"default_visibility":  metadata.StringField("DefaultVisibility", "default_visibility", ""),
	"name":                metadata.StringField("Name", "name", ""),
	"resource_type":       metadata.StringField("ResourceType", "resource_type", ""),
	"revision":            metadata.BigIntField("Revision", "revision", false),
	"sensitivity":         metadata.StringField("Sensitivity", "sensitivity", ""),
	"status":              metadata.StringField("Status", "status", ""),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
