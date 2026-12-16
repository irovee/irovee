package customercontextsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_context_snapshots"

var ResourceDefinition = metadata.BaseResource("CustomerContextSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"case_id":          metadata.UUIDField("CaseID", "case_id", false),
	"customer_ref":     metadata.StringField("CustomerRef", "customer_ref", ""),
	"snapshot_version": metadata.StringField("SnapshotVersion", "snapshot_version", ""),
	"snapshot_json":    metadata.JSONField("SnapshotJson", "snapshot_json"),
	"captured_at":      metadata.TimeField("CapturedAt", "captured_at"),
	"version":          metadata.BigIntField("Version", "version", false),
})
