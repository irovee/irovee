package transaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transactions"

var ResourceDefinition = metadata.BaseResource("Transaction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"account_id":        metadata.UUIDField("AccountID", "account_id", false),
	"amount_minor":      metadata.BigIntField("AmountMinor", "amount_minor", false),
	"authorization_ref": metadata.NullableStringField("AuthorizationRef", "authorization_ref"),
	"currency":          metadata.StringField("Currency", "currency", ""),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"metadata_json":     metadata.JSONField("MetadataJson", "metadata_json"),
	"posted_at":         metadata.NullableTimeField("PostedAt", "posted_at"),
	"request_digest":    metadata.StringField("RequestDigest", "request_digest", ""),
	"reversal_of_id":    metadata.UUIDField("ReversalOfID", "reversal_of_id", true),
	"source_ref":        metadata.StringField("SourceRef", "source_ref", ""),
	"source_type":       metadata.StringField("SourceType", "source_type", ""),
	"status":            metadata.EnumField("Status", "status", []string{"pending", "posted", "failed", "reversed"}),
	"type":              metadata.EnumField("Type", "type", []string{"credit", "authorize", "capture", "release", "reverse", "expire", "adjust"}),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
