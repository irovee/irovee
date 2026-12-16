package policyset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_sets"

var ResourceDefinition = metadata.BaseResource("PolicySet", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"policy_key":         metadata.StringField("PolicyKey", "policy_key", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"current_version_id": metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":     metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":     metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
