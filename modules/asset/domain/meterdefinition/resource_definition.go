package meterdefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "meter_definitions"

var ResourceDefinition = metadata.BaseResource("MeterDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"version_no":     metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":       metadata.UUIDField("AssetID", "asset_id", false),
	"meter_code":     metadata.StringField("MeterCode", "meter_code", ""),
	"uom_ref":        metadata.UUIDField("UomRef", "uom_ref", false),
	"reading_kind":   metadata.EnumField("ReadingKind", "reading_kind", []string{"cumulative", "interval"}),
	"rollover_value": metadata.NumericField("RolloverValue", "rollover_value", true),
	"status":         metadata.EnumField("Status", "status", []string{"active", "retired"}),
})
