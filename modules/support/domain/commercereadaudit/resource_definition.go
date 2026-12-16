package commercereadaudit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_read_audits"

var ResourceDefinition = metadata.BaseResource("CommerceReadAudit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"actor_id":      metadata.TextField("ActorID", "actor_id"),
	"actor_type":    metadata.TextField("ActorType", "actor_type"),
	"request_id":    metadata.TextField("RequestID", "request_id"),
	"purpose":       metadata.TextField("Purpose", "purpose"),
	"lookup_kind":   metadata.TextField("LookupKind", "lookup_kind"),
	"lookup_ref":    metadata.TextField("LookupRef", "lookup_ref"),
	"result_count":  metadata.IntField("ResultCount", "result_count", ""),
	"result_digest": metadata.TextField("ResultDigest", "result_digest"),
	"read_at":       metadata.TimeField("ReadAt", "read_at"),
})
