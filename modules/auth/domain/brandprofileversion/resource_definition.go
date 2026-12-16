package brandprofileversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "brand_profile_versions"

var ResourceDefinition = metadata.BaseResource("BrandProfileVersion", TableName, map[string]metadata.FieldDefinition{
	"profile_id":          metadata.UUIDField("ProfileID", "profile_id", false),
	"version":             metadata.BigIntField("Version", "version", false),
	"state":               metadata.TextField("State", "state"),
	"company_name":        metadata.TextField("CompanyName", "company_name"),
	"primary_color":       metadata.TextField("PrimaryColor", "primary_color"),
	"secondary_color":     metadata.TextField("SecondaryColor", "secondary_color"),
	"accent_color":        metadata.TextField("AccentColor", "accent_color"),
	"logo_light_asset_id": metadata.UUIDField("LogoLightAssetID", "logo_light_asset_id", true),
	"logo_dark_asset_id":  metadata.UUIDField("LogoDarkAssetID", "logo_dark_asset_id", true),
	"favicon_asset_id":    metadata.UUIDField("FaviconAssetID", "favicon_asset_id", true),
	"published_at":        metadata.NullableTimeField("PublishedAt", "published_at"),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
})
