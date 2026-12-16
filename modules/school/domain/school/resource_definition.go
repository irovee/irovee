package school

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "schools"

var ResourceDefinition = metadata.BaseResource("School", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"code":                  metadata.StringField("Code", "code", ""),
	"contact_email":         metadata.NullableStringField("ContactEmail", "contact_email"),
	"contact_phone":         metadata.NullableStringField("ContactPhone", "contact_phone"),
	"default_currency_id":   metadata.UUIDField("DefaultCurrencyID", "default_currency_id", false),
	"default_language_code": metadata.StringField("DefaultLanguageCode", "default_language_code", ""),
	"default_timezone":      metadata.StringField("DefaultTimezone", "default_timezone", ""),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"legal_name":            metadata.NullableStringField("LegalName", "legal_name"),
	"logo_file_id":          metadata.UUIDField("LogoFileID", "logo_file_id", true),
	"name":                  metadata.StringField("Name", "name", ""),
	"primary_address_id":    metadata.UUIDField("PrimaryAddressID", "primary_address_id", true),
	"registration_number":   metadata.NullableStringField("RegistrationNumber", "registration_number"),
	"school_type_id":        metadata.UUIDField("SchoolTypeID", "school_type_id", true),
	"short_name":            metadata.NullableStringField("ShortName", "short_name"),
	"status":                metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "CLOSED"}),
	"version":               metadata.BigIntField("Version", "version", false),
	"website_url":           metadata.NullableStringField("WebsiteUrl", "website_url"),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
