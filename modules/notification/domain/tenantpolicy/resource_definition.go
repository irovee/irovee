package tenantpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_policies"

var ResourceDefinition = metadata.BaseResource("TenantPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                       metadata.LegacyTenantField(false),
	"marketing_default":               metadata.StringField("MarketingDefault", "marketing_default", ""),
	"transactional_bypass_opt_out":    metadata.BoolField("TransactionalBypassOptOut", "transactional_bypass_opt_out", "true"),
	"message_body_retention_days":     metadata.IntField("MessageBodyRetentionDays", "message_body_retention_days", "90"),
	"provider_payload_retention_days": metadata.IntField("ProviderPayloadRetentionDays", "provider_payload_retention_days", "30"),
	"webhook_payload_retention_days":  metadata.IntField("WebhookPayloadRetentionDays", "webhook_payload_retention_days", "30"),
	"recipient_hash_algorithm":        metadata.StringField("RecipientHashAlgorithm", "recipient_hash_algorithm", ""),
	"token_hash_algorithm":            metadata.StringField("TokenHashAlgorithm", "token_hash_algorithm", ""),
	"hash_key_ref":                    metadata.StringField("HashKeyRef", "hash_key_ref", ""),
	"current_hash_key_version":        metadata.StringField("CurrentHashKeyVersion", "current_hash_key_version", ""),
	"previous_hash_key_versions":      metadata.JSONField("PreviousHashKeyVersions", "previous_hash_key_versions"),
	"updated_by":                      metadata.StringField("UpdatedBy", "updated_by", ""),
})
