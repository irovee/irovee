package account

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "accounts"

var ResourceDefinition = metadata.BaseResource("Account", TableName, map[string]metadata.FieldDefinition{
	"authorization_version":  metadata.IntField("AuthorizationVersion", "authorization_version", "1"),
	"display_name_encrypted": metadata.TextField("DisplayNameEncrypted", "display_name_encrypted"),
	"last_authenticated_at":  metadata.NullableTimeField("LastAuthenticatedAt", "last_authenticated_at"),
	"principal_type":         metadata.EnumField("PrincipalType", "principal_type", []string{"human", "service", "workload", "device", "agent"}),
	"realm_id":               metadata.UUIDField("RealmID", "realm_id", false),
	"security_version":       metadata.IntField("SecurityVersion", "security_version", "1"),
	"status":                 metadata.EnumField("Status", "status", []string{"pending", "active", "suspended", "locked", "deleted"}),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"failed_attempts":        metadata.IntField("FailedAttempts", "failed_attempts", "0"),
	"last_failed_at":         metadata.NullableTimeField("LastFailedAt", "last_failed_at"),
	"locked_until":           metadata.NullableTimeField("LockedUntil", "locked_until"),
	"first_authenticated_at": metadata.NullableTimeField("FirstAuthenticatedAt", "first_authenticated_at"),
})
