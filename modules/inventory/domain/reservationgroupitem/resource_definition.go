package reservationgroupitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reservation_group_items"

var ResourceDefinition = metadata.BaseResource("ReservationGroupItem", TableName, map[string]metadata.FieldDefinition{
	"group_id":       metadata.StringField("GroupID", "group_id", ""),
	"reservation_id": metadata.StringField("ReservationID", "reservation_id", ""),
	"position":       metadata.IntField("Position", "position", ""),
})
