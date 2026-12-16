package propertymedia

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "property_media"

var ResourceDefinition = metadata.BaseResource("PropertyMedia", TableName, map[string]metadata.FieldDefinition{
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":  metadata.LegacyTenantField(false),
	"owner_type": metadata.StringField("OwnerType", "owner_type", ""),
	"owner_id":   metadata.StringField("OwnerID", "owner_id", ""),
	"media_type": metadata.StringField("MediaType", "media_type", ""),
	"url":        metadata.StringField("Url", "url", ""),
	"alt_text":   metadata.NullableStringField("AltText", "alt_text"),
	"sort_order": metadata.IntField("SortOrder", "sort_order", "0"),
	"is_primary": metadata.BoolField("IsPrimary", "is_primary", "false"),
	"status":     metadata.StringField("Status", "status", ""),
})
