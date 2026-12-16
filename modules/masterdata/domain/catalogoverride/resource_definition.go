package catalogoverride

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "catalog_overrides"

var ResourceDefinition = metadata.BaseResource("CatalogOverride", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"catalog_type":            metadata.EnumField("CatalogType", "catalog_type", []string{"COUNTRY", "STATE_PROVINCE", "CITY", "CURRENCY", "LOOKUP", "LOOKUP_OPTION"}),
	"description_override":    metadata.TextField("DescriptionOverride", "description_override"),
	"effective_from":          metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":            metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"is_enabled":              metadata.BoolField("IsEnabled", "is_enabled", "true"),
	"label_override":          metadata.NullableStringField("LabelOverride", "label_override"),
	"metadata_json":           metadata.JSONField("MetadataJson", "metadata_json"),
	"sort_order_override":     metadata.NullableIntField("SortOrderOverride", "sort_order_override"),
	"status_override":         metadata.NullableStringField("StatusOverride", "status_override"),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"country_id":              metadata.UUIDField("CountryID", "country_id", true),
	"state_province_id":       metadata.UUIDField("StateProvinceID", "state_province_id", true),
	"city_id":                 metadata.UUIDField("CityID", "city_id", true),
	"currency_id":             metadata.UUIDField("CurrencyID", "currency_id", true),
	"lookup_id":               metadata.UUIDField("LookupID", "lookup_id", true),
	"lookup_option_id":        metadata.UUIDField("LookupOptionID", "lookup_option_id", true),
	"lookup_scope_key":        metadata.UUIDField("LookupScopeKey", "lookup_scope_key", true),
	"lookup_option_scope_key": metadata.UUIDField("LookupOptionScopeKey", "lookup_option_scope_key", true),
	"catalog_id":              metadata.UUIDField("CatalogID", "catalog_id", true),
})
