package ordersnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_snapshots"

var ResourceDefinition = metadata.BaseResource("OrderSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"order_id":        metadata.UUIDField("OrderID", "order_id", false),
	"order_version":   metadata.BigIntField("OrderVersion", "order_version", false),
	"snapshot_type":   metadata.StringField("SnapshotType", "snapshot_type", ""),
	"snapshot_json":   metadata.JSONField("SnapshotJson", "snapshot_json"),
	"snapshot_digest": metadata.StringField("SnapshotDigest", "snapshot_digest", ""),
})
