package translation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translations"

var ResourceDefinition = metadata.BaseResource("Translation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"context":    metadata.NullableStringField("Context", "context"),
	"is_active":  metadata.NullableBoolField("IsActive", "is_active"),
	"key":        metadata.StringField("Key", "key", ""),
	"locale":     metadata.StringField("Locale", "locale", ""),
	"lookup_id":  metadata.NullableStringField("LookupID", "lookup_id"),
	"namespace":  metadata.StringField("Namespace", "namespace", ""),
	"source":     metadata.NullableStringField("Source", "source"),
	"value":      metadata.TextField("Value", "value"),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
