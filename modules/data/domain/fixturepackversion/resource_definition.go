package fixturepackversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fixture_pack_versions"

var ResourceDefinition = metadata.BaseResource("FixturePackVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"app_id":            metadata.StringField("AppID", "app_id", ""),
	"fixture_pack_id":   metadata.StringField("FixturePackID", "fixture_pack_id", ""),
	"pack_version":      metadata.IntField("PackVersion", "pack_version", ""),
	"definition_json":   metadata.JSONField("DefinitionJson", "definition_json"),
	"definition_digest": metadata.StringField("DefinitionDigest", "definition_digest", ""),
	"state":             metadata.EnumField("State", "state", []string{"draft", "published", "superseded"}),
	"artifact_ref":      metadata.NullableStringField("ArtifactRef", "artifact_ref"),
	"artifact_digest":   metadata.NullableStringField("ArtifactDigest", "artifact_digest"),
	"published_at":      metadata.NullableTimeField("PublishedAt", "published_at"),
})
