package federatedidentity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "federated_identities"

var ResourceDefinition = metadata.BaseResource("FederatedIdentity", TableName, map[string]metadata.FieldDefinition{
	"account_id":            metadata.UUIDField("AccountID", "account_id", false),
	"connection_id":         metadata.UUIDField("ConnectionID", "connection_id", false),
	"last_authenticated_at": metadata.NullableTimeField("LastAuthenticatedAt", "last_authenticated_at"),
	"provider_subject_hash": metadata.StringField("ProviderSubjectHash", "provider_subject_hash", ""),
	"realm_id":              metadata.UUIDField("RealmID", "realm_id", false),
	"status":                metadata.EnumField("Status", "status", []string{"active", "suspended", "unlinked"}),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
