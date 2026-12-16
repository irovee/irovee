package asset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assets"

var ResourceDefinition = metadata.BaseResource("Asset", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"asset_type":   metadata.EnumField("AssetType", "asset_type", []string{"farmland", "cottage", "vehicle", "fleet_pool", "custom"}),
	"code":         metadata.StringField("Code", "code", ""),
	"description":  metadata.TextField("Description", "description"),
	"document_ref": metadata.NullableStringField("DocumentRef", "document_ref"),
	"external_ref": metadata.NullableStringField("ExternalRef", "external_ref"),
	"name":         metadata.StringField("Name", "name", ""),
	"row_version":  metadata.BigIntField("RowVersion", "row_version", false),
	"status":       metadata.EnumField("Status", "status", []string{"draft", "active", "suspended", "archived"}),
	"usage_policy": metadata.EnumField("UsagePolicy", "usage_policy", []string{"none", "nights_quota"}),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
