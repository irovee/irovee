package commercialcontextref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commercial_context_refs"

var ResourceDefinition = metadata.BaseResource("CommercialContextRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"case_id":          metadata.UUIDField("CaseID", "case_id", false),
	"owner_module":     metadata.StringField("OwnerModule", "owner_module", ""),
	"resource_type":    metadata.StringField("ResourceType", "resource_type", ""),
	"resource_ref":     metadata.StringField("ResourceRef", "resource_ref", ""),
	"producer_version": metadata.NullableStringField("ProducerVersion", "producer_version"),
	"version":          metadata.BigIntField("Version", "version", false),
})
