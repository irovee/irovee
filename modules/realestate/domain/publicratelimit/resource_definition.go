package publicratelimit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "public_rate_limits"

var ResourceDefinition = metadata.BaseResource("PublicRateLimit", TableName, map[string]metadata.FieldDefinition{
	"legacy_id":    metadata.BigIntField("LegacyID", "legacy_id", true),
	"website_id":   metadata.StringField("WebsiteID", "website_id", ""),
	"ip_address":   metadata.StringField("IpAddress", "ip_address", ""),
	"operation":    metadata.StringField("Operation", "operation", ""),
	"window_start": metadata.TimeField("WindowStart", "window_start"),
	"count":        metadata.IntField("Count", "count", "0"),
})
