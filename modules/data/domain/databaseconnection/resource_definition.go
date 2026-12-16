package databaseconnection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "database_connections"

var ResourceDefinition = metadata.BaseResource("DatabaseConnection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"name":                metadata.StringField("Name", "name", ""),
	"provider":            metadata.EnumField("Provider", "provider", []string{"POSTGRESQL"}),
	"database_url":        metadata.StringField("DatabaseUrl", "database_url", ""),
	"username":            metadata.StringField("Username", "username", ""),
	"credential_envelope": metadata.TextField("CredentialEnvelope", "credential_envelope"),
	"tls_mode":            metadata.EnumField("TlsMode", "tls_mode", []string{"verify-full"}),
	"status":              metadata.EnumField("Status", "status", []string{"inactive", "active", "degraded", "disabled"}),
	"last_tested_at":      metadata.NullableTimeField("LastTestedAt", "last_tested_at"),
	"last_error_code":     metadata.NullableStringField("LastErrorCode", "last_error_code"),
	"version":             metadata.BigIntField("Version", "version", false),
})
