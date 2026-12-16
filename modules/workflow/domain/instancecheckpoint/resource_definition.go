package instancecheckpoint

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "instance_checkpoints"

var ResourceDefinition = metadata.BaseResource("InstanceCheckpoint", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"instance_id":       metadata.StringField("InstanceID", "instance_id", ""),
	"event_sequence":    metadata.BigIntField("EventSequence", "event_sequence", false),
	"instance_revision": metadata.BigIntField("InstanceRevision", "instance_revision", false),
	"fencing_token":     metadata.BigIntField("FencingToken", "fencing_token", false),
	"state_json":        metadata.JSONField("StateJson", "state_json"),
	"state_digest":      metadata.StringField("StateDigest", "state_digest", ""),
})
