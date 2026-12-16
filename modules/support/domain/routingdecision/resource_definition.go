package routingdecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "routing_decisions"

var ResourceDefinition = metadata.BaseResource("RoutingDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"case_id":           metadata.UUIDField("CaseID", "case_id", false),
	"routing_rule_id":   metadata.UUIDField("RoutingRuleID", "routing_rule_id", true),
	"selected_queue_id": metadata.UUIDField("SelectedQueueID", "selected_queue_id", false),
	"reason_json":       metadata.JSONField("ReasonJson", "reason_json"),
	"decided_at":        metadata.TimeField("DecidedAt", "decided_at"),
	"version":           metadata.BigIntField("Version", "version", false),
})
