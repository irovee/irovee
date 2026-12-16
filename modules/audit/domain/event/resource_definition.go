package event

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "events"

var ResourceDefinition = metadata.BaseResource("Event", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"action":        metadata.StringField("Action", "action", ""),
	"actor_label":   metadata.NullableStringField("ActorLabel", "actor_label"),
	"actor_type":    metadata.EnumField("ActorType", "actor_type", []string{"user", "service", "system", "anonymous"}),
	"actor_user_id": metadata.NullableStringField("ActorUserID", "actor_user_id"),
	"after_json":    metadata.JSONField("AfterJson", "after_json"),
	"before_json":   metadata.JSONField("BeforeJson", "before_json"),
	"category":      metadata.EnumField("Category", "category", []string{"data", "security", "access", "workflow", "system", "integration"}),
	"event_number":  metadata.StringField("EventNumber", "event_number", ""),
	"ip_address":    metadata.NullableStringField("IpAddress", "ip_address"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"module":        metadata.StringField("Module", "module", ""),
	"occurred_at":   metadata.TimeField("OccurredAt", "occurred_at"),
	"request_id":    metadata.NullableStringField("RequestID", "request_id"),
	"resource":      metadata.StringField("Resource", "resource", ""),
	"resource_id":   metadata.NullableStringField("ResourceID", "resource_id"),
	"user_agent":    metadata.TextField("UserAgent", "user_agent"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
