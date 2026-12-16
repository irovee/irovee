package checkoutsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "checkout_snapshots"

var ResourceDefinition = metadata.BaseResource("CheckoutSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"checkout_id": metadata.UUIDField("CheckoutID", "checkout_id", false),
	"version":     metadata.BigIntField("Version", "version", false),
	"digest":      metadata.StringField("Digest", "digest", ""),
	"payload":     metadata.JSONField("Payload", "payload"),
})
