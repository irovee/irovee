package partnerhuboperation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_hub_operations"

var ResourceDefinition = metadata.BaseResource("PartnerHubOperation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":     metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_digest":  metadata.StringField("RequestDigest", "request_digest", ""),
	"status":          metadata.EnumField("Status", "status", []string{"running", "completed", "failed"}),
	"receipt":         metadata.JSONField("Receipt", "receipt"),
	"failure_message": metadata.StringField("FailureMessage", "failure_message", ""),
})
