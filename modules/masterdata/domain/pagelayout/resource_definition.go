package pagelayout

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "page_layouts"

var ResourceDefinition = metadata.BaseResource("PageLayout", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"layout_key":         metadata.StringField("LayoutKey", "layout_key", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"application_ref":    metadata.StringField("ApplicationRef", "application_ref", ""),
	"route_ref":          metadata.StringField("RouteRef", "route_ref", ""),
	"page_kind":          metadata.StringField("PageKind", "page_kind", ""),
	"current_version_id": metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"status":             metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "RETIRED"}),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
})
