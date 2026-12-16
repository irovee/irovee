package partnerentrychallenge

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_entry_challenges"

var ResourceDefinition = metadata.BaseResource("PartnerEntryChallenge", TableName, map[string]metadata.FieldDefinition{
	"entry_host":        metadata.TextField("EntryHost", "entry_host"),
	"email_hash":        metadata.TextField("EmailHash", "email_hash"),
	"email_ciphertext":  metadata.BytesField("EmailCiphertext", "email_ciphertext", false),
	"encryption_key_id": metadata.TextField("EncryptionKeyID", "encryption_key_id"),
	"code_hash":         metadata.TextField("CodeHash", "code_hash"),
	"status":            metadata.TextField("Status", "status"),
	"attempt_count":     metadata.IntField("AttemptCount", "attempt_count", "0"),
	"expires_at":        metadata.TimeField("ExpiresAt", "expires_at"),
	"verified_at":       metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"consumed_at":       metadata.NullableTimeField("ConsumedAt", "consumed_at"),
	"purpose":           metadata.TextField("Purpose", "purpose"),
})
