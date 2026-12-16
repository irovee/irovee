package codefile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "code_files"

var ResourceDefinition = metadata.BaseResource("CodeFile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"content":    metadata.TextField("Content", "content"),
	"kind":       metadata.EnumField("Kind", "kind", []string{"layout", "template", "section", "snippet", "config", "stylesheet", "script", "css", "javascript"}),
	"path":       metadata.StringField("Path", "path", ""),
	"revision":   metadata.IntField("Revision", "revision", "1"),
	"site_id":    metadata.StringField("SiteID", "site_id", ""),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by": metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by": metadata.StringField("UpdatedBy", "updated_by", ""),
})
