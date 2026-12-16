package layoutregion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "layout_regions"

var ResourceDefinition = metadata.BaseResource("LayoutRegion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"layout_version_id":     metadata.UUIDField("LayoutVersionID", "layout_version_id", false),
	"region_key":            metadata.StringField("RegionKey", "region_key", ""),
	"parent_region_id":      metadata.UUIDField("ParentRegionID", "parent_region_id", true),
	"ordinal":               metadata.IntField("Ordinal", "ordinal", "0"),
	"layout_mode":           metadata.StringField("LayoutMode", "layout_mode", ""),
	"responsive_rules_json": metadata.JSONField("ResponsiveRulesJson", "responsive_rules_json"),
	"style_tokens_json":     metadata.JSONField("StyleTokensJson", "style_tokens_json"),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
})
