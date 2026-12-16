package retentioneventcontractrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_event_contract_rules"

var ResourceDefinition = metadata.BaseResource("RetentionEventContractRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"module_name":     metadata.TextField("ModuleName", "module_name"),
	"manifest_digest": metadata.StringField("ManifestDigest", "manifest_digest", ""),
	"selector_key":    metadata.TextField("SelectorKey", "selector_key"),
	"selector_digest": metadata.StringField("SelectorDigest", "selector_digest", ""),
	"table_name":      metadata.EnumField("TableName", "table_name", []string{"event_outbox", "event_inbox"}),
	"event_type":      metadata.TextField("EventType", "event_type"),
	"event_version":   metadata.IntField("EventVersion", "event_version", ""),
	"retention_class": metadata.TextField("RetentionClass", "retention_class"),
})
