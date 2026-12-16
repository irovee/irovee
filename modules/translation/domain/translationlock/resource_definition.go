package translationlock

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translation_locks"

var ResourceDefinition = metadata.BaseResource("TranslationLock", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"translation_unit_id": metadata.StringField("TranslationUnitID", "translation_unit_id", ""),
	"lock_type":           metadata.StringField("LockType", "lock_type", ""),
	"owner_type":          metadata.StringField("OwnerType", "owner_type", ""),
	"owner_id":            metadata.StringField("OwnerID", "owner_id", ""),
	"fencing_token":       metadata.BigIntField("FencingToken", "fencing_token", false),
	"acquired_at":         metadata.TimeField("AcquiredAt", "acquired_at"),
	"expires_at":          metadata.TimeField("ExpiresAt", "expires_at"),
	"heartbeat_at":        metadata.NullableTimeField("HeartbeatAt", "heartbeat_at"),
})
