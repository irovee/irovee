package corporateaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "corporate_actions"

var ResourceDefinition = metadata.BaseResource("CorporateAction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"asset_id":          metadata.UUIDField("AssetID", "asset_id", false),
	"holdings_snapshot": metadata.JSONField("HoldingsSnapshot", "holdings_snapshot"),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"kind":              metadata.EnumField("Kind", "kind", []string{"split", "consolidation", "expansion"}),
	"ratio_den":         metadata.BigIntField("RatioDen", "ratio_den", false),
	"ratio_num":         metadata.BigIntField("RatioNum", "ratio_num", false),
	"recipient_holder":  metadata.NullableStringField("RecipientHolder", "recipient_holder"),
	"record_date":       metadata.TimeField("RecordDate", "record_date"),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "approved", "executed", "cancelled"}),
	"units_new":         metadata.NumericField("UnitsNew", "units_new", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
