package exchangerequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exchange_requests"

var ResourceDefinition = metadata.BaseResource("ExchangeRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"return_authorization_id": metadata.UUIDField("ReturnAuthorizationID", "return_authorization_id", false),
	"replacement_spec":        metadata.JSONField("ReplacementSpec", "replacement_spec"),
	"replacement_order_id":    metadata.UUIDField("ReplacementOrderID", "replacement_order_id", true),
	"status":                  metadata.EnumField("Status", "status", []string{"pending", "approved", "rejected", "ordered", "completed", "cancelled"}),
})
