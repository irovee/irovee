package capturepolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "capture_policies"

var ResourceDefinition = metadata.BaseResource("CapturePolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"allow_offline":            metadata.BoolField("AllowOffline", "allow_offline", "false"),
	"allowed_methods":          metadata.JSONField("AllowedMethods", "allowed_methods"),
	"code":                     metadata.StringField("Code", "code", ""),
	"duplicate_window_seconds": metadata.IntField("DuplicateWindowSeconds", "duplicate_window_seconds", "30"),
	"max_distance_meters":      metadata.IntField("MaxDistanceMeters", "max_distance_meters", "0"),
	"name":                     metadata.StringField("Name", "name", ""),
	"require_device_trust":     metadata.BoolField("RequireDeviceTrust", "require_device_trust", "true"),
	"require_location":         metadata.BoolField("RequireLocation", "require_location", "false"),
	"status":                   metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
