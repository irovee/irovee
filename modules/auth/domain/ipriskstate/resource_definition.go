package ipriskstate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "ip_risk_states"

var ResourceDefinition = metadata.BaseResource("IpRiskState", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"ip_prefix_hash":    metadata.StringField("IpPrefixHash", "ip_prefix_hash", ""),
	"failure_count":     metadata.IntField("FailureCount", "failure_count", "0"),
	"risk_score":        metadata.NumericField("RiskScore", "risk_score", false),
	"status":            metadata.StringField("Status", "status", ""),
	"window_started_at": metadata.TimeField("WindowStartedAt", "window_started_at"),
	"blocked_until":     metadata.NullableTimeField("BlockedUntil", "blocked_until"),
})
