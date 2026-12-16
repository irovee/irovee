package appenvironment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_environments"

var ResourceDefinition = metadata.BaseResource("AppEnvironment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"site_id":              metadata.StringField("SiteID", "site_id", ""),
	"environment_key":      metadata.StringField("EnvironmentKey", "environment_key", ""),
	"name":                 metadata.StringField("Name", "name", ""),
	"class":                metadata.EnumField("Class", "class", []string{"development", "test", "acceptance", "production", "preview"}),
	"position":             metadata.IntField("Position", "position", ""),
	"predecessor_id":       metadata.NullableStringField("PredecessorID", "predecessor_id"),
	"state":                metadata.EnumField("State", "state", []string{"active", "expired", "archived", "expiring"}),
	"policy_json":          metadata.JSONField("PolicyJson", "policy_json"),
	"active_deployment_id": metadata.NullableStringField("ActiveDeploymentID", "active_deployment_id"),
	"expires_at":           metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"expiry_lease_owner":   metadata.NullableStringField("ExpiryLeaseOwner", "expiry_lease_owner"),
	"expiry_lease_until":   metadata.NullableTimeField("ExpiryLeaseUntil", "expiry_lease_until"),
	"expiry_attempts":      metadata.IntField("ExpiryAttempts", "expiry_attempts", "0"),
	"expiry_error_code":    metadata.NullableStringField("ExpiryErrorCode", "expiry_error_code"),
	"expired_at":           metadata.NullableTimeField("ExpiredAt", "expired_at"),
})
