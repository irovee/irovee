package extensionpublisher

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extension_publishers"

var ResourceDefinition = metadata.BaseResource("ExtensionPublisher", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"contact_email":       metadata.StringField("ContactEmail", "contact_email", ""),
	"display_name":        metadata.StringField("DisplayName", "display_name", ""),
	"metadata":            metadata.JSONField("Metadata", "metadata"),
	"signing_key_id":      metadata.NullableStringField("SigningKeyID", "signing_key_id"),
	"verification_status": metadata.EnumField("VerificationStatus", "verification_status", []string{"unverified", "pending", "verified", "suspended"}),
	"website_url":         metadata.NullableStringField("WebsiteUrl", "website_url"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
