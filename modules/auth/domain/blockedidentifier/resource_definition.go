package blockedidentifier

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "blocked_identifiers"

var ResourceDefinition = metadata.BaseResource("BlockedIdentifier", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"identifier_type": metadata.StringField("IdentifierType", "identifier_type", ""),
	"identifier_hash": metadata.StringField("IdentifierHash", "identifier_hash", ""),
	"reason":          metadata.TextField("Reason", "reason"),
	"source":          metadata.StringField("Source", "source", ""),
	"blocked_at":      metadata.TimeField("BlockedAt", "blocked_at"),
	"blocked_until":   metadata.NullableTimeField("BlockedUntil", "blocked_until"),
	"unblocked_at":    metadata.NullableTimeField("UnblockedAt", "unblocked_at"),
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
})
