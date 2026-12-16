package reservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reservations"

var ResourceDefinition = metadata.BaseResource("Reservation", TableName, map[string]metadata.FieldDefinition{
	"created_by":               metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":               metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":                metadata.LegacyTenantField(false),
	"project_id":               metadata.StringField("ProjectID", "project_id", ""),
	"unit_id":                  metadata.StringField("UnitID", "unit_id", ""),
	"buyer_id":                 metadata.StringField("BuyerID", "buyer_id", ""),
	"reference_number":         metadata.StringField("ReferenceNumber", "reference_number", ""),
	"reservation_amount_cents": metadata.BigIntField("ReservationAmountCents", "reservation_amount_cents", false),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"reserved_at":              metadata.NullableStringField("ReservedAt", "reserved_at"),
	"expires_at":               metadata.NullableStringField("ExpiresAt", "expires_at"),
	"payment_status":           metadata.StringField("PaymentStatus", "payment_status", ""),
	"status":                   metadata.StringField("Status", "status", ""),
})
