package universesnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "universe_snapshots"

var ResourceDefinition = metadata.BaseResource("UniverseSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"name":                metadata.StringField("Name", "name", ""),
	"effective_date":      metadata.TimeField("EffectiveDate", "effective_date"),
	"symbols":             metadata.JSONField("Symbols", "symbols"),
	"revision_sha":        metadata.StringField("RevisionSha", "revision_sha", ""),
	"rules_version":       metadata.StringField("RulesVersion", "rules_version", ""),
	"source_exchange_sha": metadata.StringField("SourceExchangeSha", "source_exchange_sha", ""),
	"source_stats_sha":    metadata.StringField("SourceStatsSha", "source_stats_sha", ""),
	"member_count":        metadata.IntField("MemberCount", "member_count", "0"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
