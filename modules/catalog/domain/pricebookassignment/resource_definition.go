package pricebookassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "price_book_assignments"

var ResourceDefinition = metadata.BaseResource("PriceBookAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"channel_id":     metadata.UUIDField("ChannelID", "channel_id", false),
	"effective_from": metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"price_book_id":  metadata.UUIDField("PriceBookID", "price_book_id", false),
	"priority":       metadata.IntField("Priority", "priority", "0"),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
