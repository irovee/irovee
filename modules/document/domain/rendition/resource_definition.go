package rendition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "renditions"

var ResourceDefinition = metadata.BaseResource("Rendition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"source_version_id": metadata.UUIDField("SourceVersionID", "source_version_id", false),
	"rendition_type":    metadata.StringField("RenditionType", "rendition_type", ""),
	"profile_ref":       metadata.NullableStringField("ProfileRef", "profile_ref"),
	"blob_id":           metadata.UUIDField("BlobID", "blob_id", false),
	"checksum":          metadata.StringField("Checksum", "checksum", ""),
	"page_count":        metadata.NullableIntField("PageCount", "page_count"),
	"generated_at":      metadata.TimeField("GeneratedAt", "generated_at"),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
})
