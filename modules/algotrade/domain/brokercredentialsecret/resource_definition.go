package brokercredentialsecret

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "broker_credential_secrets"

var ResourceDefinition = metadata.BaseResource("BrokerCredentialSecret", TableName, map[string]metadata.FieldDefinition{
	"secret_ref":        metadata.TextField("SecretRef", "secret_ref"),
	"tenant_id":         metadata.LegacyTenantField(false),
	"broker_account_id": metadata.UUIDField("BrokerAccountID", "broker_account_id", false),
	"envelope":          metadata.TextField("Envelope", "envelope"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
