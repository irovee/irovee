package watermarkpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "watermark_policies"

var ResourceDefinition = metadata.BaseResource("WatermarkPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"policy_key":            metadata.StringField("PolicyKey", "policy_key", ""),
	"name":                  metadata.StringField("Name", "name", ""),
	"template_document_ref": metadata.NullableStringField("TemplateDocumentRef", "template_document_ref"),
	"rendering_json":        metadata.JSONField("RenderingJson", "rendering_json"),
	"checksum":              metadata.StringField("Checksum", "checksum", ""),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":          metadata.UUIDField("PublishedBy", "published_by", true),
	"status":                metadata.StringField("Status", "status", ""),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
})
