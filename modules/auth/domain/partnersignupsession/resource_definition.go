package partnersignupsession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_signup_sessions"

var ResourceDefinition = metadata.BaseResource("PartnerSignupSession", TableName, map[string]metadata.FieldDefinition{
	"challenge_id":     metadata.UUIDField("ChallengeID", "challenge_id", false),
	"entry_host":       metadata.TextField("EntryHost", "entry_host"),
	"email_ciphertext": metadata.BytesField("EmailCiphertext", "email_ciphertext", false),
	"token_hash":       metadata.TextField("TokenHash", "token_hash"),
	"status":           metadata.TextField("Status", "status"),
	"expires_at":       metadata.TimeField("ExpiresAt", "expires_at"),
	"consumed_at":      metadata.NullableTimeField("ConsumedAt", "consumed_at"),
})
