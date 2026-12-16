package accountpreference

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "account_preferences"

var ResourceDefinition = metadata.BaseResource("AccountPreference", TableName, map[string]metadata.FieldDefinition{
	"account_id":       metadata.UUIDField("AccountID", "account_id", false),
	"preferred_locale": metadata.StringField("PreferredLocale", "preferred_locale", ""),
	"realm_id":         metadata.UUIDField("RealmID", "realm_id", false),
	"time_zone":        metadata.StringField("TimeZone", "time_zone", ""),
	"version":          metadata.IntField("Version", "version", "1"),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
