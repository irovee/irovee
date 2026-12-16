package platformmessage

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "platform_messages"

var ResourceDefinition = metadata.BaseResource("PlatformMessage", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"locale":     metadata.StringField("Locale", "locale", ""),
	"namespace":  metadata.StringField("Namespace", "namespace", ""),
	"key":        metadata.StringField("Key", "key", ""),
	"value":      metadata.TextField("Value", "value"),
	"is_active":  metadata.BoolField("IsActive", "is_active", "true"),
	"created_by": metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by": metadata.StringField("UpdatedBy", "updated_by", ""),
})
