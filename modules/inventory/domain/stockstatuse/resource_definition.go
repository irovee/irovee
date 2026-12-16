package stockstatuse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "stock_statuses"

var ResourceDefinition = metadata.BaseResource("StockStatuse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"code":                metadata.StringField("Code", "code", ""),
	"name":                metadata.StringField("Name", "name", ""),
	"on_hand":             metadata.BoolField("OnHand", "on_hand", "true"),
	"available":           metadata.BoolField("Available", "available", "true"),
	"reservable":          metadata.BoolField("Reservable", "reservable", "true"),
	"promiseable":         metadata.BoolField("Promiseable", "promiseable", "true"),
	"transferable":        metadata.BoolField("Transferable", "transferable", "true"),
	"countable":           metadata.BoolField("Countable", "countable", "true"),
	"valuation_treatment": metadata.NullableStringField("ValuationTreatment", "valuation_treatment"),
	"sort_order":          metadata.IntField("SortOrder", "sort_order", "0"),
	"status":              metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", true),
})
