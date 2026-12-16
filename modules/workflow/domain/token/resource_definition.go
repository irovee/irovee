package token

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tokens"

var ResourceDefinition = metadata.BaseResource("Token", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"instance_id":     metadata.StringField("InstanceID", "instance_id", ""),
	"parent_token_id": metadata.NullableStringField("ParentTokenID", "parent_token_id"),
	"node_id":         metadata.StringField("NodeID", "node_id", ""),
	"state":           metadata.StringField("State", "state", ""),
	"scope_key":       metadata.StringField("ScopeKey", "scope_key", ""),
	"iteration":       metadata.IntField("Iteration", "iteration", "0"),
	"expected_tokens": metadata.IntField("ExpectedTokens", "expected_tokens", "0"),
})
