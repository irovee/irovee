package loan

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "loans"

var ResourceDefinition = metadata.BaseResource("Loan", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"name":                 metadata.StringField("Name", "name", ""),
	"loan_type":            metadata.StringField("LoanType", "loan_type", ""),
	"lender":               metadata.NullableStringField("Lender", "lender"),
	"principal_cents":      metadata.BigIntField("PrincipalCents", "principal_cents", false),
	"outstanding_cents":    metadata.BigIntField("OutstandingCents", "outstanding_cents", false),
	"interest_rate_annual": metadata.NumericField("InterestRateAnnual", "interest_rate_annual", true),
	"payment_cents":        metadata.BigIntField("PaymentCents", "payment_cents", false),
	"payment_frequency":    metadata.StringField("PaymentFrequency", "payment_frequency", ""),
	"next_payment_date":    metadata.NullableStringField("NextPaymentDate", "next_payment_date"),
	"maturity_date":        metadata.NullableStringField("MaturityDate", "maturity_date"),
	"status":               metadata.StringField("Status", "status", ""),
	"created_by":           metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":           metadata.NullableStringField("UpdatedBy", "updated_by"),
})
