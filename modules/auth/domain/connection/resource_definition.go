package connection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "connections"

var ResourceDefinition = metadata.BaseResource("Connection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"name":                        metadata.StringField("Name", "name", ""),
	"strategy":                    metadata.StringField("Strategy", "strategy", ""),
	"display_name":                metadata.NullableStringField("DisplayName", "display_name"),
	"status":                      metadata.StringField("Status", "status", ""),
	"is_domain_connection":        metadata.BoolField("IsDomainConnection", "is_domain_connection", "false"),
	"show_as_button":              metadata.BoolField("ShowAsButton", "show_as_button", "true"),
	"configuration_encrypted":     metadata.TextField("ConfigurationEncrypted", "configuration_encrypted"),
	"configuration_key_reference": metadata.NullableStringField("ConfigurationKeyReference", "configuration_key_reference"),
	"metadata":                    metadata.JSONField("Metadata", "metadata"),
	"created_by":                  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                  metadata.NullableStringField("UpdatedBy", "updated_by"),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":                     metadata.BigIntField("Version", "version", false),
})
