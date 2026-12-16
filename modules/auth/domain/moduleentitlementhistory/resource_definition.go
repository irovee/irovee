package moduleentitlementhistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "module_entitlement_history"

var ResourceDefinition = metadata.BaseResource("ModuleEntitlementHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"app_id":      metadata.UUIDField("AppID", "app_id", false),
	"module_key":  metadata.TextField("ModuleKey", "module_key"),
	"from_status": metadata.TextField("FromStatus", "from_status"),
	"to_status":   metadata.TextField("ToStatus", "to_status"),
	"reason":      metadata.TextField("Reason", "reason"),
	"actor_id":    metadata.TextField("ActorID", "actor_id"),
	"occurred_at": metadata.TimeField("OccurredAt", "occurred_at"),
})
