package eventintegrity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "event_integrity"

var ResourceDefinition = metadata.BaseResource("EventIntegrity", TableName, map[string]metadata.FieldDefinition{
	"audit_event_id": metadata.TextField("AuditEventID", "audit_event_id"),
	"event_id":       metadata.TextField("EventID", "event_id"),
	"tenant_id":      metadata.LegacyTenantField(false),
	"source_module":  metadata.TextField("SourceModule", "source_module"),
	"event_type":     metadata.TextField("EventType", "event_type"),
	"event_version":  metadata.IntField("EventVersion", "event_version", ""),
	"payload_hash":   metadata.TextField("PayloadHash", "payload_hash"),
	"hash_algorithm": metadata.TextField("HashAlgorithm", "hash_algorithm"),
	"chain_hash":     metadata.TextField("ChainHash", "chain_hash"),
	"previous_hash":  metadata.TextField("PreviousHash", "previous_hash"),
	"chain_scope":    metadata.TextField("ChainScope", "chain_scope"),
	"chain_sequence": metadata.BigIntField("ChainSequence", "chain_sequence", false),
	"computed_at":    metadata.TimeField("ComputedAt", "computed_at"),
})
