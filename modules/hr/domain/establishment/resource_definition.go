package establishment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "establishments"

var ResourceDefinition = metadata.BaseResource("Establishment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"address_id":              metadata.UUIDField("AddressID", "address_id", true),
	"code":                    metadata.StringField("Code", "code", ""),
	"country_code":            metadata.StringField("CountryCode", "country_code", ""),
	"effective_from":          metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":            metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"establishment_type_id":   metadata.UUIDField("EstablishmentTypeID", "establishment_type_id", false),
	"legal_entity_id":         metadata.UUIDField("LegalEntityID", "legal_entity_id", false),
	"name":                    metadata.StringField("Name", "name", ""),
	"registration_number":     metadata.NullableStringField("RegistrationNumber", "registration_number"),
	"state_province_id":       metadata.UUIDField("StateProvinceID", "state_province_id", true),
	"status":                  metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"tax_registration_number": metadata.NullableStringField("TaxRegistrationNumber", "tax_registration_number"),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
