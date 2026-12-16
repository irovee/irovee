package securityevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "security_events"

var ResourceDefinition = metadata.BaseResource("SecurityEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"event_type":      metadata.StringField("EventType", "event_type", ""),
	"user_id":         metadata.UUIDField("UserID", "user_id", true),
	"identifier_hash": metadata.NullableStringField("IdentifierHash", "identifier_hash"),
	"client_id":       metadata.UUIDField("ClientID", "client_id", true),
	"connection_id":   metadata.UUIDField("ConnectionID", "connection_id", true),
	"session_id":      metadata.UUIDField("SessionID", "session_id", true),
	"ip_hash":         metadata.NullableStringField("IpHash", "ip_hash"),
	"user_agent_hash": metadata.NullableStringField("UserAgentHash", "user_agent_hash"),
	"risk_score":      metadata.NumericField("RiskScore", "risk_score", true),
	"risk_level":      metadata.NullableStringField("RiskLevel", "risk_level"),
	"decision":        metadata.StringField("Decision", "decision", ""),
	"reason_codes":    metadata.JSONField("ReasonCodes", "reason_codes"),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
	"metadata":        metadata.JSONField("Metadata", "metadata"),
})
