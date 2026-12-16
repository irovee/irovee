package salepaymentterm

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sale_payment_terms"

var ResourceDefinition = metadata.BaseResource("SalePaymentTerm", TableName, map[string]metadata.FieldDefinition{
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"tenant_id":       metadata.LegacyTenantField(false),
	"booking_amount":  metadata.NumericField("BookingAmount", "booking_amount", false),
	"code":            metadata.StringField("Code", "code", ""),
	"currency_code":   metadata.StringField("CurrencyCode", "currency_code", ""),
	"current_version": metadata.IntField("CurrentVersion", "current_version", "0"),
	"name":            metadata.StringField("Name", "name", ""),
	"plan_type":       metadata.EnumField("PlanType", "plan_type", []string{"time_bound", "construction_linked", "hybrid"}),
	"project_id":      metadata.UUIDField("ProjectID", "project_id", false),
	"reservation_id":  metadata.UUIDField("ReservationID", "reservation_id", true),
	"sale_id":         metadata.UUIDField("SaleID", "sale_id", false),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "published", "superseded", "cancelled"}),
	"total_amount":    metadata.NumericField("TotalAmount", "total_amount", false),
	"unit_id":         metadata.UUIDField("UnitID", "unit_id", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"customer_ref":    metadata.StringField("CustomerRef", "customer_ref", ""),
})
