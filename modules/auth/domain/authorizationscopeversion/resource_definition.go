package authorizationscopeversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "authorization_scope_versions"

var ResourceDefinition = metadata.BaseResource("AuthorizationScopeVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"app_id":                metadata.UUIDField("AppID", "app_id", false),
	"principal_type":        metadata.StringField("PrincipalType", "principal_type", ""),
	"principal_id":          metadata.UUIDField("PrincipalID", "principal_id", false),
	"authorization_version": metadata.BigIntField("AuthorizationVersion", "authorization_version", false),
})
