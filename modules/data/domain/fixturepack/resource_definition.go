package fixturepack

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fixture_packs"

var ResourceDefinition = metadata.BaseResource("FixturePack", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"app_id":          metadata.StringField("AppID", "app_id", ""),
	"pack_key":        metadata.StringField("PackKey", "pack_key", ""),
	"name":            metadata.StringField("Name", "name", ""),
	"current_version": metadata.IntField("CurrentVersion", "current_version", "1"),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"version":         metadata.BigIntField("Version", "version", false),
})
