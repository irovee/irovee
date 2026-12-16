package room

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "rooms"

var ResourceDefinition = metadata.BaseResource("Room", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"accessibility_features_json": metadata.JSONField("AccessibilityFeaturesJson", "accessibility_features_json"),
	"building":                    metadata.NullableStringField("Building", "building"),
	"campus_id":                   metadata.UUIDField("CampusID", "campus_id", false),
	"capacity":                    metadata.IntField("Capacity", "capacity", "0"),
	"code":                        metadata.StringField("Code", "code", ""),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"floor":                       metadata.NullableStringField("Floor", "floor"),
	"latitude":                    metadata.NumericField("Latitude", "latitude", true),
	"longitude":                   metadata.NumericField("Longitude", "longitude", true),
	"name":                        metadata.StringField("Name", "name", ""),
	"room_type_id":                metadata.UUIDField("RoomTypeID", "room_type_id", true),
	"school_id":                   metadata.UUIDField("SchoolID", "school_id", false),
	"status":                      metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "MAINTENANCE"}),
	"version":                     metadata.BigIntField("Version", "version", false),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
