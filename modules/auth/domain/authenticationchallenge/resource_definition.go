package authenticationchallenge

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "authentication_challenges"

var ResourceDefinition = metadata.BaseResource("AuthenticationChallenge", TableName, map[string]metadata.FieldDefinition{
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
	"realm_id":           metadata.UUIDField("RealmID", "realm_id", false),
	"application_id":     metadata.UUIDField("ApplicationID", "application_id", false),
	"account_id":         metadata.UUIDField("AccountID", "account_id", true),
	"purpose":            metadata.StringField("Purpose", "purpose", ""),
	"ceremony_kind":      metadata.StringField("CeremonyKind", "ceremony_kind", ""),
	"challenge_hash":     metadata.StringField("ChallengeHash", "challenge_hash", ""),
	"subject_ref":        metadata.NullableStringField("SubjectRef", "subject_ref"),
	"binding_digest":     metadata.NullableStringField("BindingDigest", "binding_digest"),
	"encrypted_material": metadata.TextField("EncryptedMaterial", "encrypted_material"),
	"status":             metadata.StringField("Status", "status", ""),
	"attempt_count":      metadata.IntField("AttemptCount", "attempt_count", "0"),
	"expires_at":         metadata.TimeField("ExpiresAt", "expires_at"),
	"consumed_at":        metadata.NullableTimeField("ConsumedAt", "consumed_at"),
	"verified_at":        metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"assurance_level":    metadata.StringField("AssuranceLevel", "assurance_level", ""),
	"step_up_expires_at": metadata.NullableTimeField("StepUpExpiresAt", "step_up_expires_at"),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
