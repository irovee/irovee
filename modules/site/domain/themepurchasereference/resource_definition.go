package themepurchasereference

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "theme_purchase_references"

var ResourceDefinition = metadata.BaseResource("ThemePurchaseReference", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"amount_cents":       metadata.BigIntField("AmountCents", "amount_cents", false),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"last_event_at":      metadata.NullableTimeField("LastEventAt", "last_event_at"),
	"payment_module_ref": metadata.StringField("PaymentModuleRef", "payment_module_ref", ""),
	"payment_status":     metadata.EnumField("PaymentStatus", "payment_status", []string{"pending", "authorized", "captured", "failed", "cancelled"}),
	"projection_payload": metadata.JSONField("ProjectionPayload", "projection_payload"),
	"provider_reference": metadata.NullableStringField("ProviderReference", "provider_reference"),
	"theme_id":           metadata.StringField("ThemeID", "theme_id", ""),
	"theme_license_id":   metadata.NullableStringField("ThemeLicenseID", "theme_license_id"),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
})
