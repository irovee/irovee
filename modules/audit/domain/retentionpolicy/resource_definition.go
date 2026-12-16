package retentionpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_policies"

var ResourceDefinition = metadata.BaseResource("RetentionPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"archive_before_delete": metadata.BoolField("ArchiveBeforeDelete", "archive_before_delete", "false"),
	"category":              metadata.EnumField("Category", "category", []string{"data", "security", "access", "workflow", "system", "integration", "all"}),
	"code":                  metadata.StringField("Code", "code", ""),
	"metadata_json":         metadata.JSONField("MetadataJson", "metadata_json"),
	"module":                metadata.NullableStringField("Module", "module"),
	"name":                  metadata.StringField("Name", "name", ""),
	"retention_days":        metadata.IntField("RetentionDays", "retention_days", "365"),
	"status":                metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
})
