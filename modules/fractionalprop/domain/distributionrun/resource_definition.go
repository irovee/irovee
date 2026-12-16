package distributionrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "distribution_runs"

var ResourceDefinition = metadata.BaseResource("DistributionRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"asset_id":          metadata.UUIDField("AssetID", "asset_id", false),
	"currency":          metadata.StringField("Currency", "currency", ""),
	"distributable":     metadata.NumericField("Distributable", "distributable", false),
	"expense_amount":    metadata.NumericField("ExpenseAmount", "expense_amount", false),
	"fee_amount":        metadata.NumericField("FeeAmount", "fee_amount", false),
	"fee_rule_version":  metadata.BigIntField("FeeRuleVersion", "fee_rule_version", false),
	"gross_amount":      metadata.NumericField("GrossAmount", "gross_amount", false),
	"holdings_snapshot": metadata.JSONField("HoldingsSnapshot", "holdings_snapshot"),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"net_amount":        metadata.NumericField("NetAmount", "net_amount", false),
	"period_end":        metadata.TimeField("PeriodEnd", "period_end"),
	"period_start":      metadata.TimeField("PeriodStart", "period_start"),
	"record_date":       metadata.TimeField("RecordDate", "record_date"),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "calculated", "approved", "paid", "void"}),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
