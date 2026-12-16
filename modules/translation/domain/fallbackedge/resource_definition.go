package fallbackedge

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fallback_edges"

var ResourceDefinition = metadata.BaseResource("FallbackEdge", TableName, map[string]metadata.FieldDefinition{
	"policy_version_id":    metadata.StringField("PolicyVersionID", "policy_version_id", ""),
	"from_locale_id":       metadata.StringField("FromLocaleID", "from_locale_id", ""),
	"to_locale_id":         metadata.StringField("ToLocaleID", "to_locale_id", ""),
	"priority":             metadata.IntField("Priority", "priority", "0"),
	"condition_scope_json": metadata.JSONField("ConditionScopeJson", "condition_scope_json"),
	"status":               metadata.StringField("Status", "status", ""),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
})
