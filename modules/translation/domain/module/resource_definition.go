package module

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "modules"

var ResourceDefinition = metadata.BaseResource("Module", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"application_id":       metadata.StringField("ApplicationID", "application_id", ""),
	"module_key":           metadata.StringField("ModuleKey", "module_key", ""),
	"name":                 metadata.StringField("Name", "name", ""),
	"owner_team_ref":       metadata.NullableStringField("OwnerTeamRef", "owner_team_ref"),
	"default_namespace_id": metadata.NullableStringField("DefaultNamespaceID", "default_namespace_id"),
	"status":               metadata.StringField("Status", "status", ""),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
})
