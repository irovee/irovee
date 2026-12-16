package themelicense

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "theme_licenses"

var ResourceDefinition = metadata.BaseResource("ThemeLicense", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"expires_at":           metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"license_type":         metadata.EnumField("LicenseType", "license_type", []string{"tenant", "private_assignment", "platform_grant"}),
	"metadata":             metadata.JSONField("Metadata", "metadata"),
	"payment_reference_id": metadata.NullableStringField("PaymentReferenceID", "payment_reference_id"),
	"revoked_at":           metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"starts_at":            metadata.NullableTimeField("StartsAt", "starts_at"),
	"status":               metadata.EnumField("Status", "status", []string{"active", "pending_payment", "expired", "revoked"}),
	"theme_id":             metadata.StringField("ThemeID", "theme_id", ""),
	"theme_version_id":     metadata.NullableStringField("ThemeVersionID", "theme_version_id"),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":           metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":           metadata.NullableStringField("UpdatedBy", "updated_by"),
})
