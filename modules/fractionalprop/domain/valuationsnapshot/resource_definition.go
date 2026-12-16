package valuationsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "valuation_snapshots"

var ResourceDefinition = metadata.BaseResource("ValuationSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"asset_id":       metadata.UUIDField("AssetID", "asset_id", false),
	"currency":       metadata.StringField("Currency", "currency", ""),
	"inputs_ref":     metadata.NullableStringField("InputsRef", "inputs_ref"),
	"method":         metadata.EnumField("Method", "method", []string{"appraisal", "income_capitalization", "comparable_sales", "book_value", "manual"}),
	"per_unit_value": metadata.NumericField("PerUnitValue", "per_unit_value", false),
	"record_date":    metadata.TimeField("RecordDate", "record_date"),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
	"status":         metadata.EnumField("Status", "status", []string{"draft", "approved", "superseded", "void"}),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
