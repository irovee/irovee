package suppression

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "suppressions"

var ResourceDefinition = metadata.BaseResource("Suppression", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"audience_id":                metadata.NullableStringField("AudienceID", "audience_id"),
	"contact_id":                 metadata.NullableStringField("ContactID", "contact_id"),
	"channel":                    metadata.StringField("Channel", "channel", ""),
	"reason":                     metadata.NullableStringField("Reason", "reason"),
	"source":                     metadata.NullableStringField("Source", "source"),
	"notes":                      metadata.TextField("Notes", "notes"),
	"created_by":                 metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                 metadata.NullableStringField("UpdatedBy", "updated_by"),
	"suppressed_at":              metadata.NullableTimeField("SuppressedAt", "suppressed_at"),
	"topic":                      metadata.NullableStringField("Topic", "topic"),
	"recipient_hash":             metadata.NullableStringField("RecipientHash", "recipient_hash"),
	"recipient_hash_algorithm":   metadata.StringField("RecipientHashAlgorithm", "recipient_hash_algorithm", ""),
	"recipient_hash_key_version": metadata.NullableStringField("RecipientHashKeyVersion", "recipient_hash_key_version"),
	"expires_at":                 metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"reversed_at":                metadata.NullableTimeField("ReversedAt", "reversed_at"),
})
