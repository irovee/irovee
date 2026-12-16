package partnerlead

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_leads"

var ResourceDefinition = metadata.BaseResource("PartnerLead", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"captured_at":     metadata.TimeField("CapturedAt", "captured_at"),
	"command_digest":  metadata.StringField("CommandDigest", "command_digest", ""),
	"email":           metadata.StringField("Email", "email", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"message":         metadata.NullableStringField("Message", "message"),
	"name":            metadata.StringField("Name", "name", ""),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref": metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"phone":       metadata.NullableStringField("Phone", "phone"),
	"product_key": metadata.EnumField("ProductKey", "product_key", []string{"school", "real_estate", "realestate"}),
	"site_id":     metadata.UUIDField("SiteID", "site_id", false),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
