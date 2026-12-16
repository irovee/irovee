package gpsposition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "gps_positions"

var ResourceDefinition = metadata.BaseResource("GpsPosition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"accuracy_meters":  metadata.NumericField("AccuracyMeters", "accuracy_meters", true),
	"captured_at":      metadata.TimeField("CapturedAt", "captured_at"),
	"gps_device_id":    metadata.UUIDField("GpsDeviceID", "gps_device_id", false),
	"heading_degrees":  metadata.NumericField("HeadingDegrees", "heading_degrees", true),
	"latitude":         metadata.NumericField("Latitude", "latitude", false),
	"longitude":        metadata.NumericField("Longitude", "longitude", false),
	"provider_payload": metadata.JSONField("ProviderPayload", "provider_payload"),
	"quality_status":   metadata.EnumField("QualityStatus", "quality_status", []string{"ACCEPTED", "STALE", "IMPOSSIBLE", "REJECTED"}),
	"speed_kph":        metadata.NumericField("SpeedKph", "speed_kph", true),
	"trip_id":          metadata.UUIDField("TripID", "trip_id", true),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
