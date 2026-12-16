package objectdefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "object_definitions"

var ResourceDefinition = metadata.BaseResource("ObjectDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"app_id":           metadata.StringField("AppID", "app_id", ""),
	"object_key":       metadata.StringField("ObjectKey", "object_key", ""),
	"display_name":     metadata.StringField("DisplayName", "display_name", ""),
	"storage_strategy": metadata.EnumField("StorageStrategy", "storage_strategy", []string{"MODULE", "DOCUMENT", "EXTERNAL", "VIRTUAL", "RELATIONAL"}),
	"current_version":  metadata.IntField("CurrentVersion", "current_version", "1"),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"version":          metadata.BigIntField("Version", "version", false),
})
