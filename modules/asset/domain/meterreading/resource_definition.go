package meterreading

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "meter_readings"

var ResourceDefinition = metadata.BaseResource("MeterReading", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"version_no":          metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"meter_id":            metadata.UUIDField("MeterID", "meter_id", false),
	"reading_at":          metadata.TimeField("ReadingAt", "reading_at"),
	"reading_value":       metadata.NumericField("ReadingValue", "reading_value", false),
	"source_type":         metadata.StringField("SourceType", "source_type", ""),
	"source_ref":          metadata.NullableStringField("SourceRef", "source_ref"),
	"corrects_reading_id": metadata.UUIDField("CorrectsReadingID", "corrects_reading_id", true),
})
