package egovanonymousrecovery

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_anonymous_recovery"

var ResourceDefinition = metadata.BaseResource("EgovAnonymousRecovery", TableName, map[string]metadata.FieldDefinition{
	"case_id":                  metadata.UUIDField("CaseID", "case_id", false),
	"verifier_digest":          metadata.StringField("VerifierDigest", "verifier_digest", ""),
	"notification_contact_ref": metadata.TextField("NotificationContactRef", "notification_contact_ref"),
	"issued_at":                metadata.TimeField("IssuedAt", "issued_at"),
	"expires_at":               metadata.TimeField("ExpiresAt", "expires_at"),
	"rotated_at":               metadata.NullableTimeField("RotatedAt", "rotated_at"),
	"revoked_at":               metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"status":                   metadata.EnumField("Status", "status", []string{"ACTIVE", "ROTATED", "REVOKED", "EXPIRED"}),
	"row_version":              metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":               metadata.TextField("CreatedBy", "created_by"),
	"updated_by":               metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":                metadata.LegacyTenantField(false),
})
