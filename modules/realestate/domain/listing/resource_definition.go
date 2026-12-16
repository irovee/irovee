package listing

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "listings"

var ResourceDefinition = metadata.BaseResource("Listing", TableName, map[string]metadata.FieldDefinition{
	"created_by":          metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":          metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":           metadata.LegacyTenantField(false),
	"website_id":          metadata.StringField("WebsiteID", "website_id", ""),
	"project_id":          metadata.StringField("ProjectID", "project_id", ""),
	"unit_id":             metadata.StringField("UnitID", "unit_id", ""),
	"slug":                metadata.StringField("Slug", "slug", ""),
	"title":               metadata.StringField("Title", "title", ""),
	"summary":             metadata.NullableStringField("Summary", "summary"),
	"description":         metadata.TextField("Description", "description"),
	"display_price_cents": metadata.BigIntField("DisplayPriceCents", "display_price_cents", false),
	"currency_code":       metadata.StringField("CurrencyCode", "currency_code", ""),
	"is_featured":         metadata.BoolField("IsFeatured", "is_featured", "false"),
	"status":              metadata.StringField("Status", "status", ""),
	"published_at":        metadata.NullableStringField("PublishedAt", "published_at"),
})
