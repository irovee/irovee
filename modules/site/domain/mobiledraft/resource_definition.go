package mobiledraft

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mobile_drafts"

var ResourceDefinition = metadata.BaseResource("MobileDraft", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"definition":        metadata.JSONField("Definition", "definition"),
	"mobile_app_id":     metadata.StringField("MobileAppID", "mobile_app_id", ""),
	"revision":          metadata.IntField("Revision", "revision", "1"),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "valid", "invalid"}),
	"validation_report": metadata.JSONField("ValidationReport", "validation_report"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
})
