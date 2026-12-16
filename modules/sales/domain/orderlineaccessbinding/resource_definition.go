package orderlineaccessbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_line_access_bindings"

var ResourceDefinition = metadata.BaseResource("OrderLineAccessBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"order_id":      metadata.UUIDField("OrderID", "order_id", false),
	"order_line_id": metadata.UUIDField("OrderLineID", "order_line_id", false),
	"line_ref":      metadata.StringField("LineRef", "line_ref", ""),
})
