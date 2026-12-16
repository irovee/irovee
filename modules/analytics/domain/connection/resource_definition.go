package connection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "connections"

var ResourceDefinition = metadata.BaseResource("Connection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"base_url":              metadata.StringField("BaseUrl", "base_url", ""),
	"code":                  metadata.StringField("Code", "code", ""),
	"credential_secret_ref": metadata.StringField("CredentialSecretRef", "credential_secret_ref", ""),
	"name":                  metadata.StringField("Name", "name", ""),
	"revision":              metadata.BigIntField("Revision", "revision", false),
	"source_module":         metadata.StringField("SourceModule", "source_module", ""),
	"status":                metadata.EnumField("Status", "status", []string{"active", "inactive", "error"}),
	"timeout_seconds":       metadata.IntField("TimeoutSeconds", "timeout_seconds", "5"),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
})
