package rateversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "rate_versions"

var ResourceDefinition = metadata.BaseResource("RateVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"component_code":    metadata.StringField("ComponentCode", "component_code", ""),
	"customer_type":     metadata.EnumField("CustomerType", "customer_type", []string{"all", "b2b", "b2c"}),
	"effective_from":    metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":      metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"jurisdiction_ref":  metadata.StringField("JurisdictionRef", "jurisdiction_ref", ""),
	"line_kind":         metadata.EnumField("LineKind", "line_kind", []string{"all", "merchandise", "shipping", "digital"}),
	"policy_version_id": metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"priority":          metadata.IntField("Priority", "priority", "0"),
	"rate_basis_points": metadata.BigIntField("RateBasisPoints", "rate_basis_points", false),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"tax_category_ref":  metadata.StringField("TaxCategoryRef", "tax_category_ref", ""),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
