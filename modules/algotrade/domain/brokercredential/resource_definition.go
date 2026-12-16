package brokercredential

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "broker_credentials"

var ResourceDefinition = metadata.BaseResource("BrokerCredential", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"data":              metadata.JSONField("Data", "data"),
	"secret_ref":        metadata.TextField("SecretRef", "secret_ref"),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "active", "disabled", "expired", "revoked"}),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":        metadata.StringField("AccountID", "account_id", ""),
	"broker":            metadata.StringField("Broker", "broker", ""),
	"broker_account_id": metadata.StringField("BrokerAccountID", "broker_account_id", ""),
	"credential_type":   metadata.EnumField("CredentialType", "credential_type", []string{"api_key", "oauth", "wallet", "session", "token"}),
	"environment":       metadata.EnumField("Environment", "environment", []string{"paper", "sandbox", "live"}),
	"expires_at":        metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"last_verified_at":  metadata.NullableTimeField("LastVerifiedAt", "last_verified_at"),
	"secret_key_id":     metadata.UUIDField("SecretKeyID", "secret_key_id", true),
})
