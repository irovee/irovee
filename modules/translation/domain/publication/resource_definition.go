package publication

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "publications"

var ResourceDefinition = metadata.BaseResource("Publication", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"locale":       metadata.StringField("Locale", "locale", ""),
	"revision":     metadata.BigIntField("Revision", "revision", false),
	"messages":     metadata.JSONField("Messages", "messages"),
	"checksum":     metadata.StringField("Checksum", "checksum", ""),
	"published_at": metadata.TimeField("PublishedAt", "published_at"),
	"published_by": metadata.StringField("PublishedBy", "published_by", ""),
})
