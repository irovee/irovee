package namespace

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "namespaces"

var ResourceDefinition = metadata.BaseResource("Namespace", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"project_id":             metadata.NullableStringField("ProjectID", "project_id"),
	"application_id":         metadata.NullableStringField("ApplicationID", "application_id"),
	"module_id":              metadata.NullableStringField("ModuleID", "module_id"),
	"namespace_key":          metadata.StringField("NamespaceKey", "namespace_key", ""),
	"description":            metadata.TextField("Description", "description"),
	"key_policy_id":          metadata.NullableStringField("KeyPolicyID", "key_policy_id"),
	"current_source_version": metadata.NullableStringField("CurrentSourceVersion", "current_source_version"),
	"status":                 metadata.StringField("Status", "status", ""),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
