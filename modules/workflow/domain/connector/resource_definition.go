package connector

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "connectors"

var ResourceDefinition = metadata.BaseResource("Connector", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"connector_key":  metadata.StringField("ConnectorKey", "connector_key", ""),
	"connector_type": metadata.StringField("ConnectorType", "connector_type", ""),
	"name":           metadata.StringField("Name", "name", ""),
	"config":         metadata.JSONField("Config", "config"),
	"secret_ref":     metadata.NullableStringField("SecretRef", "secret_ref"),
	"enabled":        metadata.BoolField("Enabled", "enabled", "true"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
