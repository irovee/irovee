package reservationdemand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reservation_demands"

var ResourceDefinition = metadata.BaseResource("ReservationDemand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"group_id":                metadata.UUIDField("GroupID", "group_id", false),
	"owner_line_id":           metadata.UUIDField("OwnerLineID", "owner_line_id", false),
	"item_binding_id":         metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"requested_quantity":      metadata.NumericField("RequestedQuantity", "requested_quantity", false),
	"uom_id":                  metadata.UUIDField("UomID", "uom_id", false),
	"required_by_at":          metadata.NullableTimeField("RequiredByAt", "required_by_at"),
	"ship_to_service_area_id": metadata.UUIDField("ShipToServiceAreaID", "ship_to_service_area_id", true),
	"substitution_policy":     metadata.TextField("SubstitutionPolicy", "substitution_policy"),
	"split_policy":            metadata.TextField("SplitPolicy", "split_policy"),
	"priority":                metadata.IntField("Priority", "priority", "0"),
	"status":                  metadata.EnumField("Status", "status", []string{"open", "partially_fulfilled", "fulfilled", "cancelled"}),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", true),
})
