package asset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assets"

var ResourceDefinition = metadata.BaseResource("Asset", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"name":       metadata.StringField("Name", "name", ""),
	"type":       metadata.StringField("Type", "type", ""),
	"url":        metadata.StringField("Url", "url", ""),
	"thumb_url":  metadata.NullableStringField("ThumbUrl", "thumb_url"),
	"mime_type":  metadata.NullableStringField("MimeType", "mime_type"),
	"size_bytes": metadata.BigIntField("SizeBytes", "size_bytes", false),
	"metadata":   metadata.JSONField("Metadata", "metadata"),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
})
