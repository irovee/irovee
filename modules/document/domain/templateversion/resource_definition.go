package templateversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "template_versions"

var ResourceDefinition = metadata.BaseResource("TemplateVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"template_id":           metadata.UUIDField("TemplateID", "template_id", false),
	"version_number":        metadata.IntField("VersionNumber", "version_number", ""),
	"renderer_ref":          metadata.StringField("RendererRef", "renderer_ref", ""),
	"variable_schema_json":  metadata.JSONField("VariableSchemaJson", "variable_schema_json"),
	"layout_document_ref":   metadata.StringField("LayoutDocumentRef", "layout_document_ref", ""),
	"checksum":              metadata.StringField("Checksum", "checksum", ""),
	"workflow_instance_ref": metadata.NullableStringField("WorkflowInstanceRef", "workflow_instance_ref"),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":          metadata.UUIDField("PublishedBy", "published_by", true),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
})
