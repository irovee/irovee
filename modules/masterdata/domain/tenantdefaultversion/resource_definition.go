package tenantdefaultversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_default_versions"

var ResourceDefinition = metadata.BaseResource("TenantDefaultVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"version_number":  metadata.BigIntField("VersionNumber", "version_number", false),
	"source_revision": metadata.StringField("SourceRevision", "source_revision", ""),
	"effective_from":  metadata.TimeField("EffectiveFrom", "effective_from"),
	"payload_json":    metadata.JSONField("PayloadJson", "payload_json"),
	"published_at":    metadata.TimeField("PublishedAt", "published_at"),
	"actor_ref":       metadata.StringField("ActorRef", "actor_ref", ""),
})
