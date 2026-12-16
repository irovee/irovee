package gpsdevice

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "gps_devices"

var ResourceDefinition = metadata.BaseResource("GpsDevice", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"last_seen_at":              metadata.NullableTimeField("LastSeenAt", "last_seen_at"),
	"provider_device_reference": metadata.StringField("ProviderDeviceReference", "provider_device_reference", ""),
	"provider_id":               metadata.UUIDField("ProviderID", "provider_id", true),
	"school_id":                 metadata.UUIDField("SchoolID", "school_id", false),
	"secret_reference":          metadata.NullableStringField("SecretReference", "secret_reference"),
	"status":                    metadata.EnumField("Status", "status", []string{"ACTIVE", "OFFLINE", "REVOKED", "INACTIVE"}),
	"version":                   metadata.BigIntField("Version", "version", false),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
