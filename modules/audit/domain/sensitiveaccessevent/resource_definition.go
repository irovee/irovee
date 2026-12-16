package sensitiveaccessevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sensitive_access_events"

var ResourceDefinition = metadata.BaseResource("SensitiveAccessEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"access_event_id": metadata.TextField("AccessEventID", "access_event_id"),
	"actor_type":      metadata.TextField("ActorType", "actor_type"),
	"actor_id":        metadata.TextField("ActorID", "actor_id"),
	"purpose":         metadata.TextField("Purpose", "purpose"),
	"action":          metadata.EnumField("Action", "action", []string{"search", "view", "export", "download", "retention_override", "legal_hold"}),
	"resource_type":   metadata.TextField("ResourceType", "resource_type"),
	"resource_id":     metadata.TextField("ResourceID", "resource_id"),
	"correlation_id":  metadata.TextField("CorrelationID", "correlation_id"),
	"outcome":         metadata.EnumField("Outcome", "outcome", []string{"success", "denied", "failure"}),
	"content_hash":    metadata.TextField("ContentHash", "content_hash"),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
})
