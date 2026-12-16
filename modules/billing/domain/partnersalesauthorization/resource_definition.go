package partnersalesauthorization

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_sales_authorizations"

var ResourceDefinition = metadata.BaseResource("PartnerSalesAuthorization", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"allowed_capabilities": metadata.JSONField("AllowedCapabilities", "allowed_capabilities"),
	"authorization_key":    metadata.StringField("AuthorizationKey", "authorization_key", ""),
	"currency":             metadata.StringField("Currency", "currency", ""),
	"effective_from":       metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_until":      metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"limit_ceilings":       metadata.JSONField("LimitCeilings", "limit_ceilings"),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":             metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"product_key":             metadata.EnumField("ProductKey", "product_key", []string{"school", "real_estate", "erp", "shopping", "site", "pebbleauth", "realestate", "algotrade"}),
	"status":                  metadata.EnumField("Status", "status", []string{"active", "suspended", "expired", "revoked"}),
	"wholesale_agreement_ref": metadata.StringField("WholesaleAgreementRef", "wholesale_agreement_ref", ""),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
