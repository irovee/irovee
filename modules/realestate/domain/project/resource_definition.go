package project

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "projects"

var ResourceDefinition = metadata.BaseResource("Project", TableName, map[string]metadata.FieldDefinition{
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":       metadata.LegacyTenantField(false),
	"website_id":      metadata.NullableStringField("WebsiteID", "website_id"),
	"code":            metadata.StringField("Code", "code", ""),
	"name":            metadata.StringField("Name", "name", ""),
	"developer_name":  metadata.NullableStringField("DeveloperName", "developer_name"),
	"project_type":    metadata.StringField("ProjectType", "project_type", ""),
	"country":         metadata.NullableStringField("Country", "country"),
	"state":           metadata.NullableStringField("State", "state"),
	"city":            metadata.NullableStringField("City", "city"),
	"locality":        metadata.NullableStringField("Locality", "locality"),
	"address_line1":   metadata.NullableStringField("AddressLine1", "address_line1"),
	"latitude":        metadata.NullableStringField("Latitude", "latitude"),
	"longitude":       metadata.NullableStringField("Longitude", "longitude"),
	"rera_number":     metadata.NullableStringField("ReraNumber", "rera_number"),
	"launch_date":     metadata.NullableStringField("LaunchDate", "launch_date"),
	"possession_date": metadata.NullableStringField("PossessionDate", "possession_date"),
	"status":          metadata.StringField("Status", "status", ""),
})
