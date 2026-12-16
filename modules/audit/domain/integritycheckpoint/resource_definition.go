package integritycheckpoint

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "integrity_checkpoints"

var ResourceDefinition = metadata.BaseResource("IntegrityCheckpoint", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"chain_scope":              metadata.TextField("ChainScope", "chain_scope"),
	"first_sequence":           metadata.BigIntField("FirstSequence", "first_sequence", false),
	"last_sequence":            metadata.BigIntField("LastSequence", "last_sequence", false),
	"event_count":              metadata.BigIntField("EventCount", "event_count", false),
	"root_hash":                metadata.TextField("RootHash", "root_hash"),
	"previous_checkpoint_hash": metadata.TextField("PreviousCheckpointHash", "previous_checkpoint_hash"),
	"status":                   metadata.EnumField("Status", "status", []string{"sealed", "verified", "failed"}),
	"sealed_at":                metadata.TimeField("SealedAt", "sealed_at"),
})
