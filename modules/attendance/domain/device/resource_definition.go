package device

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "devices"

var ResourceDefinition = metadata.BaseResource("Device", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"capabilities":  metadata.JSONField("Capabilities", "capabilities"),
	"code":          metadata.StringField("Code", "code", ""),
	"device_type":   metadata.EnumField("DeviceType", "device_type", []string{"terminal", "mobile", "web", "kiosk", "integration"}),
	"external_ref":  metadata.StringField("ExternalRef", "external_ref", ""),
	"last_seen_at":  metadata.NullableTimeField("LastSeenAt", "last_seen_at"),
	"name":          metadata.StringField("Name", "name", ""),
	"provider":      metadata.StringField("Provider", "provider", ""),
	"scope_node_id": metadata.NullableStringField("ScopeNodeID", "scope_node_id"),
	"status":        metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"trust_status":  metadata.EnumField("TrustStatus", "trust_status", []string{"pending", "trusted", "suspended", "revoked"}),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
