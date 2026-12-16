package provider

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "providers"

var ResourceDefinition = metadata.BaseResource("Provider", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"base_url":             metadata.NullableStringField("BaseUrl", "base_url"),
	"capabilities":         metadata.JSONField("Capabilities", "capabilities"),
	"code":                 metadata.StringField("Code", "code", ""),
	"kind":                 metadata.EnumField("Kind", "kind", []string{"openai", "azure_openai", "anthropic", "google", "aws_bedrock", "local", "custom"}),
	"metadata":             metadata.JSONField("Metadata", "metadata"),
	"name":                 metadata.StringField("Name", "name", ""),
	"secret_ref":           metadata.StringField("SecretRef", "secret_ref", ""),
	"status":               metadata.EnumField("Status", "status", []string{"draft", "active", "disabled", "retired"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"api_version":          metadata.NullableStringField("ApiVersion", "api_version"),
	"health_status":        metadata.NullableStringField("HealthStatus", "health_status"),
	"last_health_check_at": metadata.NullableTimeField("LastHealthCheckAt", "last_health_check_at"),
	"max_retries":          metadata.NullableIntField("MaxRetries", "max_retries"),
	"organization_ref":     metadata.NullableStringField("OrganizationRef", "organization_ref"),
	"project_ref":          metadata.NullableStringField("ProjectRef", "project_ref"),
	"region":               metadata.NullableStringField("Region", "region"),
	"timeout_ms":           metadata.NullableIntField("TimeoutMs", "timeout_ms"),
	"version":              metadata.NullableIntField("Version", "version"),
})
