package partnerloginhandoff

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_login_handoffs"

var ResourceDefinition = metadata.BaseResource("PartnerLoginHandoff", TableName, map[string]metadata.FieldDefinition{
	"challenge_id": metadata.UUIDField("ChallengeID", "challenge_id", false),
	// legacy: carried-over customer_tenant_id (descriptor/reference, not a scope discriminator).
	"customer_tenant_id": metadata.LegacyCarried(metadata.UUIDField("CustomerTenantID", "customer_tenant_id", false)),
	"customer_host":      metadata.TextField("CustomerHost", "customer_host"),
	"token_hash":         metadata.TextField("TokenHash", "token_hash"),
	"status":             metadata.TextField("Status", "status"),
	"expires_at":         metadata.TimeField("ExpiresAt", "expires_at"),
	"consumed_at":        metadata.NullableTimeField("ConsumedAt", "consumed_at"),
})
