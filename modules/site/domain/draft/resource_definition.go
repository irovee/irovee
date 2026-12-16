package draft

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "drafts"

var ResourceDefinition = metadata.BaseResource("Draft", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"revision":          metadata.IntField("Revision", "revision", "1"),
	"site_id":           metadata.StringField("SiteID", "site_id", ""),
	"snapshot":          metadata.JSONField("Snapshot", "snapshot"),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "valid", "invalid"}),
	"validation_report": metadata.JSONField("ValidationReport", "validation_report"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
