package providerbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "provider_bindings"

var ResourceDefinition = metadata.BaseResource("ProviderBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"app_id":                    metadata.StringField("AppID", "app_id", ""),
	"binding_key":               metadata.StringField("BindingKey", "binding_key", ""),
	"integration_connection_id": metadata.StringField("IntegrationConnectionID", "integration_connection_id", ""),
	"operation_key":             metadata.StringField("OperationKey", "operation_key", ""),
	"request_mapping_json":      metadata.JSONField("RequestMappingJson", "request_mapping_json"),
	"response_mapping_json":     metadata.JSONField("ResponseMappingJson", "response_mapping_json"),
	"enabled":                   metadata.BoolField("Enabled", "enabled", "false"),
	"version":                   metadata.BigIntField("Version", "version", false),
	"environment_key":           metadata.StringField("EnvironmentKey", "environment_key", ""),
})
