package hold

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "holds"

var ResourceDefinition = metadata.BaseResource("Hold", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"account_id":      metadata.UUIDField("AccountID", "account_id", false),
	"amount_minor":    metadata.BigIntField("AmountMinor", "amount_minor", false),
	"captured_minor":  metadata.BigIntField("CapturedMinor", "captured_minor", false),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"expires_at":      metadata.TimeField("ExpiresAt", "expires_at"),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"released_minor":  metadata.BigIntField("ReleasedMinor", "released_minor", false),
	"request_digest":  metadata.StringField("RequestDigest", "request_digest", ""),
	"row_version":     metadata.IntField("RowVersion", "row_version", "1"),
	"source_ref":      metadata.StringField("SourceRef", "source_ref", ""),
	"source_type":     metadata.StringField("SourceType", "source_type", ""),
	"status":          metadata.EnumField("Status", "status", []string{"authorized", "partially_captured", "captured", "released", "expired"}),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
