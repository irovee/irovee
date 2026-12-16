package policyset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_sets"

var ResourceDefinition = metadata.BaseResource("PolicySet", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"code":               metadata.StringField("Code", "code", ""),
	"country_code":       metadata.NullableStringField("CountryCode", "country_code"),
	"description":        metadata.TextField("Description", "description"),
	"name":               metadata.StringField("Name", "name", ""),
	"population_profile": metadata.EnumField("PopulationProfile", "population_profile", []string{"workforce", "student", "patient", "visitor", "event", "universal"}),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "retired", "archived"}),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
