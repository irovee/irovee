package mobilesigningprofileref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mobile_signing_profile_refs"

var ResourceDefinition = metadata.BaseResource("MobileSigningProfileRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"bundle_identifier":  metadata.StringField("BundleIdentifier", "bundle_identifier", ""),
	"expires_at":         metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"platform":           metadata.StringField("Platform", "platform", ""),
	"profile_key":        metadata.StringField("ProfileKey", "profile_key", ""),
	"signing_secret_ref": metadata.StringField("SigningSecretRef", "signing_secret_ref", ""),
	"site_id":            metadata.UUIDField("SiteID", "site_id", false),
	"status":             metadata.EnumField("Status", "status", []string{"active", "suspended", "revoked"}),
	"team_or_issuer_ref": metadata.StringField("TeamOrIssuerRef", "team_or_issuer_ref", ""),
	"valid_from":         metadata.TimeField("ValidFrom", "valid_from"),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
