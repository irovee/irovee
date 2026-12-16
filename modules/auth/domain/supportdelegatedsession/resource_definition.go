package supportdelegatedsession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "support_delegated_sessions"

var ResourceDefinition = metadata.BaseResource("SupportDelegatedSession", TableName, map[string]metadata.FieldDefinition{
	"grant_id":   metadata.UUIDField("GrantID", "grant_id", false),
	"session_id": metadata.UUIDField("SessionID", "session_id", false),
	"tenant_id":  metadata.LegacyTenantField(false),
	"linked_at":  metadata.TimeField("LinkedAt", "linked_at"),
})
