package sellableselectionbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sellable_selection_bindings"

var ResourceDefinition = metadata.BaseResource("SellableSelectionBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"product_version_id":         metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"variant_version_id":         metadata.UUIDField("VariantVersionID", "variant_version_id", false),
	"channel_id":                 metadata.UUIDField("ChannelID", "channel_id", false),
	"currency_code":              metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":          metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"tax_category_ref":           metadata.StringField("TaxCategoryRef", "tax_category_ref", ""),
	"inventory_item_binding_ref": metadata.UUIDField("InventoryItemBindingRef", "inventory_item_binding_ref", false),
	"inventory_uom_ref":          metadata.UUIDField("InventoryUomRef", "inventory_uom_ref", false),
	"inventory_node_ref":         metadata.UUIDField("InventoryNodeRef", "inventory_node_ref", false),
	"owner_evidence_ref":         metadata.UUIDField("OwnerEvidenceRef", "owner_evidence_ref", false),
	"owner_evidence_digest":      metadata.StringField("OwnerEvidenceDigest", "owner_evidence_digest", ""),
	"status":                     metadata.EnumField("Status", "status", []string{"active", "retired"}),
	"valid_from":                 metadata.TimeField("ValidFrom", "valid_from"),
	"valid_until":                metadata.NullableTimeField("ValidUntil", "valid_until"),
})
