package chainhead

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "chain_heads"

var ResourceDefinition = metadata.BaseResource("ChainHead", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(true),
	"chain_scope":   metadata.TextField("ChainScope", "chain_scope"),
	"last_sequence": metadata.BigIntField("LastSequence", "last_sequence", false),
	"last_hash":     metadata.TextField("LastHash", "last_hash"),
	"last_event_id": metadata.TextField("LastEventID", "last_event_id"),
})
