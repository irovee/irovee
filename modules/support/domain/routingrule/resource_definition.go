package routingrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "routing_rules"

var ResourceDefinition = metadata.BaseResource("RoutingRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"priority":        metadata.IntField("Priority", "priority", "100"),
	"condition_json":  metadata.JSONField("ConditionJson", "condition_json"),
	"target_queue_id": metadata.UUIDField("TargetQueueID", "target_queue_id", false),
	"status":          metadata.StringField("Status", "status", ""),
	"version":         metadata.BigIntField("Version", "version", false),
})
