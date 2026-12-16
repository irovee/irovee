package partnerprovisioningoperation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_provisioning_operations"

var ResourceDefinition = metadata.BaseResource("PartnerProvisioningOperation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"brand_snapshot":  metadata.JSONField("BrandSnapshot", "brand_snapshot"),
	"customer_name":   metadata.StringField("CustomerName", "customer_name", ""),
	"customer_slug":   metadata.StringField("CustomerSlug", "customer_slug", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":      metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"product_key":      metadata.EnumField("ProductKey", "product_key", []string{"school", "real_estate", "erp", "shopping", "site", "pebbleauth", "realestate", "algotrade"}),
	"request_digest":   metadata.StringField("RequestDigest", "request_digest", ""),
	"requested_domain": metadata.NullableStringField("RequestedDomain", "requested_domain"),
	"site_id":          metadata.UUIDField("SiteID", "site_id", true),
	"status":           metadata.EnumField("Status", "status", []string{"planned", "active", "archive_pending", "archived", "failed"}),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
