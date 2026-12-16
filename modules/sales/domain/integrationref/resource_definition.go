package integrationref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "integration_refs"

var ResourceDefinition = metadata.BaseResource("IntegrationRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"order_id":        metadata.UUIDField("OrderID", "order_id", false),
	"owner_module":    metadata.StringField("OwnerModule", "owner_module", ""),
	"ref_type":        metadata.StringField("RefType", "ref_type", ""),
	"external_ref":    metadata.StringField("ExternalRef", "external_ref", ""),
	"source_event_id": metadata.StringField("SourceEventID", "source_event_id", ""),
	"amount_minor":    metadata.BigIntField("AmountMinor", "amount_minor", true),
	"status":          metadata.StringField("Status", "status", ""),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
})
