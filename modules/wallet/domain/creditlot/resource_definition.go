package creditlot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "credit_lots"

var ResourceDefinition = metadata.BaseResource("CreditLot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"account_id":      metadata.UUIDField("AccountID", "account_id", false),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"expires_at":      metadata.TimeField("ExpiresAt", "expires_at"),
	"original_minor":  metadata.BigIntField("OriginalMinor", "original_minor", false),
	"remaining_minor": metadata.BigIntField("RemainingMinor", "remaining_minor", false),
	"row_version":     metadata.IntField("RowVersion", "row_version", "1"),
	"source_ref":      metadata.StringField("SourceRef", "source_ref", ""),
	"source_type":     metadata.StringField("SourceType", "source_type", ""),
	"status":          metadata.EnumField("Status", "status", []string{"active", "exhausted", "expired", "reversed"}),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"locked_until":    metadata.NullableTimeField("LockedUntil", "locked_until"),
})
