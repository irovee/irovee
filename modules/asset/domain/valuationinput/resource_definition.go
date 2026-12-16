package valuationinput

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "valuation_inputs"

var ResourceDefinition = metadata.BaseResource("ValuationInput", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"version_no":    metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":      metadata.UUIDField("AssetID", "asset_id", false),
	"input_type":    metadata.StringField("InputType", "input_type", ""),
	"numeric_value": metadata.NumericField("NumericValue", "numeric_value", true),
	"currency_code": metadata.NullableStringField("CurrencyCode", "currency_code"),
	"effective_at":  metadata.TimeField("EffectiveAt", "effective_at"),
	"evidence_ref":  metadata.StringField("EvidenceRef", "evidence_ref", ""),
})
