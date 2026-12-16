package impairmentinput

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "impairment_inputs"

var ResourceDefinition = metadata.BaseResource("ImpairmentInput", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"version_no":                   metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":                     metadata.UUIDField("AssetID", "asset_id", false),
	"indicator_code":               metadata.StringField("IndicatorCode", "indicator_code", ""),
	"observed_at":                  metadata.TimeField("ObservedAt", "observed_at"),
	"severity":                     metadata.EnumField("Severity", "severity", []string{"low", "medium", "high", "critical"}),
	"estimated_recoverable_amount": metadata.NumericField("EstimatedRecoverableAmount", "estimated_recoverable_amount", true),
	"currency_code":                metadata.NullableStringField("CurrencyCode", "currency_code"),
	"evidence_ref":                 metadata.StringField("EvidenceRef", "evidence_ref", ""),
})
