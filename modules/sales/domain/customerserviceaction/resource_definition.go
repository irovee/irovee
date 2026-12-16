package customerserviceaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_service_actions"

var ResourceDefinition = metadata.BaseResource("CustomerServiceAction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"order_id":         metadata.UUIDField("OrderID", "order_id", false),
	"action_type":      metadata.StringField("ActionType", "action_type", ""),
	"actor_ref":        metadata.StringField("ActorRef", "actor_ref", ""),
	"reason_code":      metadata.StringField("ReasonCode", "reason_code", ""),
	"outcome":          metadata.StringField("Outcome", "outcome", ""),
	"support_case_ref": metadata.NullableStringField("SupportCaseRef", "support_case_ref"),
})
