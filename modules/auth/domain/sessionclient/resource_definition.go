package sessionclient

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "session_clients"

var ResourceDefinition = metadata.BaseResource("SessionClient", TableName, map[string]metadata.FieldDefinition{
	"session_id":    metadata.UUIDField("SessionID", "session_id", false),
	"tenant_id":     metadata.LegacyTenantField(false),
	"client_id":     metadata.UUIDField("ClientID", "client_id", false),
	"authorized_at": metadata.TimeField("AuthorizedAt", "authorized_at"),
	"last_used_at":  metadata.NullableTimeField("LastUsedAt", "last_used_at"),
	"logout_at":     metadata.NullableTimeField("LogoutAt", "logout_at"),
})
