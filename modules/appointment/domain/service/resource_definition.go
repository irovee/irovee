package service

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "services"

var ResourceDefinition = metadata.BaseResource("Service", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"active":                metadata.BoolField("Active", "active", "true"),
	"booking_mode":          metadata.EnumField("BookingMode", "booking_mode", []string{"auto_confirm", "approval_required"}),
	"buffer_after_minutes":  metadata.IntField("BufferAfterMinutes", "buffer_after_minutes", "0"),
	"buffer_before_minutes": metadata.IntField("BufferBeforeMinutes", "buffer_before_minutes", "0"),
	"capacity":              metadata.IntField("Capacity", "capacity", "1"),
	"code":                  metadata.StringField("Code", "code", ""),
	"currency_code":         metadata.StringField("CurrencyCode", "currency_code", ""),
	"description":           metadata.TextField("Description", "description"),
	"duration_minutes":      metadata.IntField("DurationMinutes", "duration_minutes", "30"),
	"metadata_json":         metadata.JSONField("MetadataJson", "metadata_json"),
	"name":                  metadata.StringField("Name", "name", ""),
	"payment_required":      metadata.BoolField("PaymentRequired", "payment_required", "false"),
	"price_minor":           metadata.IntField("PriceMinor", "price_minor", "0"),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
})
