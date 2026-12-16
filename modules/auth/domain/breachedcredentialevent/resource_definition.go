package breachedcredentialevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "breached_credential_events"

var ResourceDefinition = metadata.BaseResource("BreachedCredentialEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"user_id":            metadata.UUIDField("UserID", "user_id", false),
	"connection_id":      metadata.UUIDField("ConnectionID", "connection_id", true),
	"detected_at":        metadata.TimeField("DetectedAt", "detected_at"),
	"provider_reference": metadata.NullableStringField("ProviderReference", "provider_reference"),
	"resolution_status":  metadata.StringField("ResolutionStatus", "resolution_status", ""),
	"resolved_at":        metadata.NullableTimeField("ResolvedAt", "resolved_at"),
})
