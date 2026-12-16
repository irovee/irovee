package returnauthorization

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "return_authorizations"

var ResourceDefinition = metadata.BaseResource("ReturnAuthorization", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"order_id":        metadata.UUIDField("OrderID", "order_id", false),
	"rma_number":      metadata.StringField("RmaNumber", "rma_number", ""),
	"reason_code":     metadata.StringField("ReasonCode", "reason_code", ""),
	"line_quantities": metadata.JSONField("LineQuantities", "line_quantities"),
	"status":          metadata.EnumField("Status", "status", []string{"authorized", "in_transit", "received", "inspected", "closed", "rejected"}),
	"expires_at":      metadata.NullableTimeField("ExpiresAt", "expires_at"),
})
