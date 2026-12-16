package accountidentifier

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "account_identifiers"

var ResourceDefinition = metadata.BaseResource("AccountIdentifier", TableName, map[string]metadata.FieldDefinition{
	"account_id":              metadata.UUIDField("AccountID", "account_id", false),
	"display_value_encrypted": metadata.TextField("DisplayValueEncrypted", "display_value_encrypted"),
	"identifier_type":         metadata.EnumField("IdentifierType", "identifier_type", []string{"email", "phone", "username", "federated"}),
	"normalized_hash":         metadata.StringField("NormalizedHash", "normalized_hash", ""),
	"realm_id":                metadata.UUIDField("RealmID", "realm_id", false),
	"recycled_after":          metadata.NullableTimeField("RecycledAfter", "recycled_after"),
	"status":                  metadata.EnumField("Status", "status", []string{"pending", "verified", "suspended", "retired"}),
	"verified_at":             metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
