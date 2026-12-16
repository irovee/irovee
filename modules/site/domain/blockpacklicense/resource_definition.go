package blockpacklicense

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "block_pack_licenses"

var ResourceDefinition = metadata.BaseResource("BlockPackLicense", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"block_pack_key":       metadata.StringField("BlockPackKey", "block_pack_key", ""),
	"license_status":       metadata.EnumField("LicenseStatus", "license_status", []string{"active", "expired", "revoked", "pending_payment"}),
	"payment_reference_id": metadata.NullableStringField("PaymentReferenceID", "payment_reference_id"),
	"pricing_model":        metadata.EnumField("PricingModel", "pricing_model", []string{"free", "paid", "private", "included"}),
	"provider_key":         metadata.StringField("ProviderKey", "provider_key", ""),
	"revoked_at":           metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"valid_from":           metadata.NullableTimeField("ValidFrom", "valid_from"),
	"valid_until":          metadata.NullableTimeField("ValidUntil", "valid_until"),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":           metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":           metadata.NullableStringField("UpdatedBy", "updated_by"),
})
