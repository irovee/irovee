package address

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "addresses"

var ResourceDefinition = metadata.BaseResource("Address", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"address_line1":       metadata.StringField("AddressLine1", "address_line1", ""),
	"address_line2":       metadata.NullableStringField("AddressLine2", "address_line2"),
	"address_line3":       metadata.NullableStringField("AddressLine3", "address_line3"),
	"care_of":             metadata.NullableStringField("CareOf", "care_of"),
	"city_id":             metadata.UUIDField("CityID", "city_id", true),
	"country_id":          metadata.UUIDField("CountryID", "country_id", false),
	"district":            metadata.NullableStringField("District", "district"),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"formatted_address":   metadata.TextField("FormattedAddress", "formatted_address"),
	"landmark":            metadata.NullableStringField("Landmark", "landmark"),
	"latitude":            metadata.NumericField("Latitude", "latitude", true),
	"longitude":           metadata.NumericField("Longitude", "longitude", true),
	"po_box":              metadata.NullableStringField("PoBox", "po_box"),
	"postal_code":         metadata.NullableStringField("PostalCode", "postal_code"),
	"source_reference":    metadata.NullableStringField("SourceReference", "source_reference"),
	"source_system":       metadata.NullableStringField("SourceSystem", "source_system"),
	"state_province_id":   metadata.UUIDField("StateProvinceID", "state_province_id", true),
	"subdistrict":         metadata.NullableStringField("Subdistrict", "subdistrict"),
	"timezone":            metadata.NullableStringField("Timezone", "timezone"),
	"verification_status": metadata.EnumField("VerificationStatus", "verification_status", []string{"NOT_VERIFIED", "PENDING", "VERIFIED", "FAILED"}),
	"verified_at":         metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"version":             metadata.BigIntField("Version", "version", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
