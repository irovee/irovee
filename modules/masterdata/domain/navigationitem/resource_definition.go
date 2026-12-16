package navigationitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "navigation_items"

var ResourceDefinition = metadata.BaseResource("NavigationItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"navigation_version_id":   metadata.UUIDField("NavigationVersionID", "navigation_version_id", false),
	"item_key":                metadata.StringField("ItemKey", "item_key", ""),
	"parent_item_id":          metadata.UUIDField("ParentItemID", "parent_item_id", true),
	"ordinal":                 metadata.IntField("Ordinal", "ordinal", "0"),
	"label_translation_key":   metadata.StringField("LabelTranslationKey", "label_translation_key", ""),
	"route_ref":               metadata.NullableStringField("RouteRef", "route_ref"),
	"component_ref":           metadata.NullableStringField("ComponentRef", "component_ref"),
	"required_permission_ref": metadata.NullableStringField("RequiredPermissionRef", "required_permission_ref"),
	"icon_ref":                metadata.NullableStringField("IconRef", "icon_ref"),
	"visibility_rule_json":    metadata.JSONField("VisibilityRuleJson", "visibility_rule_json"),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
})
