package template

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "templates"

var ResourceDefinition = metadata.BaseResource("Template", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"template_key":       metadata.StringField("TemplateKey", "template_key", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"document_kind":      metadata.StringField("DocumentKind", "document_kind", ""),
	"current_version_id": metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"status":             metadata.StringField("Status", "status", ""),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
})
