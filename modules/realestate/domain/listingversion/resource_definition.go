package listingversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "listing_versions"

var ResourceDefinition = metadata.BaseResource("ListingVersion", TableName, map[string]metadata.FieldDefinition{
	"created_by":          metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":          metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":           metadata.LegacyTenantField(false),
	"listing_id":          metadata.StringField("ListingID", "listing_id", ""),
	"website_id":          metadata.NullableStringField("WebsiteID", "website_id"),
	"project_id":          metadata.NullableStringField("ProjectID", "project_id"),
	"unit_id":             metadata.NullableStringField("UnitID", "unit_id"),
	"version_no":          metadata.IntField("VersionNo", "version_no", "1"),
	"title":               metadata.NullableStringField("Title", "title"),
	"slug":                metadata.NullableStringField("Slug", "slug"),
	"summary":             metadata.NullableStringField("Summary", "summary"),
	"display_price_cents": metadata.BigIntField("DisplayPriceCents", "display_price_cents", false),
	"currency_code":       metadata.NullableStringField("CurrencyCode", "currency_code"),
	"status":              metadata.NullableStringField("Status", "status"),
	"published_at":        metadata.NullableStringField("PublishedAt", "published_at"),
})
