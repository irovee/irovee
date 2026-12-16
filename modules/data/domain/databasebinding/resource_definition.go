package databasebinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "database_bindings"

var ResourceDefinition = metadata.BaseResource("DatabaseBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"app_id":                   metadata.StringField("AppID", "app_id", ""),
	"connection_id":            metadata.StringField("ConnectionID", "connection_id", ""),
	"provider":                 metadata.EnumField("Provider", "provider", []string{"POSTGRESQL"}),
	"schema_name":              metadata.StringField("SchemaName", "schema_name", ""),
	"state":                    metadata.EnumField("State", "state", []string{"pending", "ready", "degraded", "disabled"}),
	"active_schema_release_id": metadata.NullableStringField("ActiveSchemaReleaseID", "active_schema_release_id"),
	"version":                  metadata.BigIntField("Version", "version", false),
	"environment_key":          metadata.StringField("EnvironmentKey", "environment_key", ""),
})
