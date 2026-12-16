package navigationset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "navigation_sets"

var ResourceDefinition = metadata.BaseResource("NavigationSet", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"set_key":            metadata.StringField("SetKey", "set_key", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"application_ref":    metadata.StringField("ApplicationRef", "application_ref", ""),
	"current_version_id": metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"status":             metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "RETIRED"}),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
})
