package shoppingorderlink

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shopping_order_links"

var ResourceDefinition = metadata.BaseResource("ShoppingOrderLink", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                      metadata.LegacyTenantField(false),
	"amount_minor_snapshot":          metadata.BigIntField("AmountMinorSnapshot", "amount_minor_snapshot", false),
	"currency_code_snapshot":         metadata.StringField("CurrencyCodeSnapshot", "currency_code_snapshot", ""),
	"fulfillment_status_snapshot":    metadata.StringField("FulfillmentStatusSnapshot", "fulfillment_status_snapshot", ""),
	"guardian_auth_user_id":          metadata.UUIDField("GuardianAuthUserID", "guardian_auth_user_id", true),
	"payment_status_snapshot":        metadata.StringField("PaymentStatusSnapshot", "payment_status_snapshot", ""),
	"school_id":                      metadata.UUIDField("SchoolID", "school_id", false),
	"shopping_order_id":              metadata.StringField("ShoppingOrderID", "shopping_order_id", ""),
	"shopping_order_status_snapshot": metadata.StringField("ShoppingOrderStatusSnapshot", "shopping_order_status_snapshot", ""),
	"source_event_id":                metadata.StringField("SourceEventID", "source_event_id", ""),
	"source_event_version":           metadata.IntField("SourceEventVersion", "source_event_version", ""),
	"source_order_version":           metadata.BigIntField("SourceOrderVersion", "source_order_version", false),
	"source_updated_at":              metadata.TimeField("SourceUpdatedAt", "source_updated_at"),
	"student_id":                     metadata.UUIDField("StudentID", "student_id", false),
	"synced_at":                      metadata.TimeField("SyncedAt", "synced_at"),
	"created_by":                     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
