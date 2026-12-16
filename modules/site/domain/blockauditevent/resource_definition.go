package blockauditevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "block_audit_events"

var ResourceDefinition = metadata.BaseResource("BlockAuditEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"actor_id":       metadata.NullableStringField("ActorID", "actor_id"),
	"block_pack_key": metadata.NullableStringField("BlockPackKey", "block_pack_key"),
	"block_type":     metadata.NullableStringField("BlockType", "block_type"),
	"event_type":     metadata.StringField("EventType", "event_type", ""),
	"occurred_at":    metadata.TimeField("OccurredAt", "occurred_at"),
	"payload":        metadata.JSONField("Payload", "payload"),
	"provider_key":   metadata.NullableStringField("ProviderKey", "provider_key"),
	"request_id":     metadata.NullableStringField("RequestID", "request_id"),
	"site_id":        metadata.NullableStringField("SiteID", "site_id"),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
})
