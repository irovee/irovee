package provideraccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "provider_accounts"

var ResourceDefinition = metadata.BaseResource("ProviderAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"provider_id":           metadata.StringField("ProviderID", "provider_id", ""),
	"provider_code":         metadata.StringField("ProviderCode", "provider_code", ""),
	"provider_account_code": metadata.StringField("ProviderAccountCode", "provider_account_code", ""),
	"display_name":          metadata.StringField("DisplayName", "display_name", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"enabled":               metadata.BoolField("Enabled", "enabled", "true"),
	"capabilities":          metadata.JSONField("Capabilities", "capabilities"),
	"secret_ref":            metadata.NullableStringField("SecretRef", "secret_ref"),
	"webhook_secret_ref":    metadata.NullableStringField("WebhookSecretRef", "webhook_secret_ref"),
	"merchant_mode":         metadata.EnumField("MerchantMode", "merchant_mode", []string{"tenant_direct", "platform_merchant"}),
	"beneficiary_ref":       metadata.NullableStringField("BeneficiaryRef", "beneficiary_ref"),
	"connected_account_ref": metadata.NullableStringField("ConnectedAccountRef", "connected_account_ref"),
})
