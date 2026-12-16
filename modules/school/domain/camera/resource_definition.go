package camera

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cameras"

var ResourceDefinition = metadata.BaseResource("Camera", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"campus_id":                 metadata.UUIDField("CampusID", "campus_id", true),
	"location":                  metadata.NullableStringField("Location", "location"),
	"name":                      metadata.StringField("Name", "name", ""),
	"privacy_classification":    metadata.EnumField("PrivacyClassification", "privacy_classification", []string{"INTERNAL", "RESTRICTED", "RESTRICTED_CHILD_DATA"}),
	"provider_camera_reference": metadata.StringField("ProviderCameraReference", "provider_camera_reference", ""),
	"provider_id":               metadata.UUIDField("ProviderID", "provider_id", true),
	"retention_days":            metadata.IntField("RetentionDays", "retention_days", "30"),
	"school_id":                 metadata.UUIDField("SchoolID", "school_id", false),
	"status":                    metadata.EnumField("Status", "status", []string{"ACTIVE", "OFFLINE", "MAINTENANCE", "INACTIVE"}),
	"stream_secret_reference":   metadata.NullableStringField("StreamSecretReference", "stream_secret_reference"),
	"vehicle_id":                metadata.UUIDField("VehicleID", "vehicle_id", true),
	"version":                   metadata.BigIntField("Version", "version", false),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
