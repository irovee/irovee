package pricebook

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "price_books"

var ResourceDefinition = metadata.BaseResource("PriceBook", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"catalog_id":                   metadata.UUIDField("CatalogID", "catalog_id", false),
	"code":                         metadata.StringField("Code", "code", ""),
	"currency_code":                metadata.StringField("CurrencyCode", "currency_code", ""),
	"current_published_version_id": metadata.UUIDField("CurrentPublishedVersionID", "current_published_version_id", true),
	"name":                         metadata.StringField("Name", "name", ""),
	"status":                       metadata.EnumField("Status", "status", []string{"active", "retired"}),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
