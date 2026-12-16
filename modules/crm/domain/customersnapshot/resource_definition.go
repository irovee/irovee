package customersnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_snapshots"

var ResourceDefinition = metadata.BaseResource("CustomerSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	// legacy: carried-over customer_id (descriptor/reference, not a scope discriminator).
	"customer_id":       metadata.LegacyCarried(metadata.UUIDField("CustomerID", "customer_id", false)),
	"aggregate_version": metadata.BigIntField("AggregateVersion", "aggregate_version", false),
	"digest":            metadata.StringField("Digest", "digest", ""),
	"payload":           metadata.JSONField("Payload", "payload"),
	"published_at":      metadata.TimeField("PublishedAt", "published_at"),
})
