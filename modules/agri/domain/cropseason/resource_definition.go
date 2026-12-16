package cropseason

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "crop_seasons"

var ResourceDefinition = metadata.BaseResource("CropSeason", TableName, map[string]metadata.FieldDefinition{
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":  metadata.LegacyTenantField(false),
	"farm_id":    metadata.NullableStringField("FarmID", "farm_id"),
	"name":       metadata.StringField("Name", "name", ""),
	"start_date": metadata.TimeField("StartDate", "start_date"),
	"end_date":   metadata.TimeField("EndDate", "end_date"),
	"purpose":    metadata.NullableStringField("Purpose", "purpose"),
	"status":     metadata.EnumField("Status", "status", []string{"planned", "active", "completed", "cancelled"}),
})
