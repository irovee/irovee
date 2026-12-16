package educationinstitution

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "education_institutions"

var ResourceDefinition = metadata.BaseResource("EducationInstitution", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"city_id":             metadata.UUIDField("CityID", "city_id", true),
	"code":                metadata.StringField("Code", "code", ""),
	"country_code":        metadata.NullableStringField("CountryCode", "country_code"),
	"institution_type_id": metadata.UUIDField("InstitutionTypeID", "institution_type_id", true),
	"name":                metadata.StringField("Name", "name", ""),
	"state_province_id":   metadata.UUIDField("StateProvinceID", "state_province_id", true),
	"status":              metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "DRAFT"}),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
