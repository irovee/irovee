package layoutcomponentbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "layout_component_bindings"

var ResourceDefinition = metadata.BaseResource("LayoutComponentBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"layout_version_id":       metadata.UUIDField("LayoutVersionID", "layout_version_id", false),
	"region_id":               metadata.UUIDField("RegionID", "region_id", false),
	"binding_key":             metadata.StringField("BindingKey", "binding_key", ""),
	"component_ref":           metadata.StringField("ComponentRef", "component_ref", ""),
	"ordinal":                 metadata.IntField("Ordinal", "ordinal", "0"),
	"configuration_json":      metadata.JSONField("ConfigurationJson", "configuration_json"),
	"data_contract_ref":       metadata.NullableStringField("DataContractRef", "data_contract_ref"),
	"required_permission_ref": metadata.NullableStringField("RequiredPermissionRef", "required_permission_ref"),
	"visibility_rule_json":    metadata.JSONField("VisibilityRuleJson", "visibility_rule_json"),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
})
