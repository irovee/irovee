package capitalizationref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "capitalization_refs"

var ResourceDefinition = metadata.BaseResource("CapitalizationRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"version_no":           metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":             metadata.UUIDField("AssetID", "asset_id", false),
	"accounting_asset_ref": metadata.UUIDField("AccountingAssetRef", "accounting_asset_ref", false),
	"decision_ref":         metadata.StringField("DecisionRef", "decision_ref", ""),
	"capitalized_at":       metadata.TimeField("CapitalizedAt", "capitalized_at"),
	"amount":               metadata.NumericField("Amount", "amount", false),
	"currency_code":        metadata.StringField("CurrencyCode", "currency_code", ""),
})
