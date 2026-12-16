package allowanceclaim

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allowance_claims"

var ResourceDefinition = metadata.BaseResource("AllowanceClaim", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"report_line_id":     metadata.UUIDField("ReportLineID", "report_line_id", false),
	"allowance_type":     metadata.EnumField("AllowanceType", "allowance_type", []string{"mileage", "per_diem"}),
	"rate_ref":           metadata.StringField("RateRef", "rate_ref", ""),
	"quantity":           metadata.NumericField("Quantity", "quantity", false),
	"unit_code":          metadata.StringField("UnitCode", "unit_code", ""),
	"rate_amount":        metadata.NumericField("RateAmount", "rate_amount", false),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"reduction_json":     metadata.JSONField("ReductionJson", "reduction_json"),
	"calculated_amount":  metadata.NumericField("CalculatedAmount", "calculated_amount", false),
	"calculation_digest": metadata.StringField("CalculationDigest", "calculation_digest", ""),
	"created_by_ref":     metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
