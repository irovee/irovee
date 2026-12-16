package customformversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_form_versions"

var ResourceDefinition = metadata.BaseResource("CustomFormVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"effective_from":   metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"form_id":          metadata.UUIDField("FormID", "form_id", false),
	"published_at":     metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":     metadata.UUIDField("PublishedBy", "published_by", true),
	"revision_number":  metadata.IntField("RevisionNumber", "revision_number", "1"),
	"status":           metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "ARCHIVED"}),
	"version":          metadata.BigIntField("Version", "version", false),
	"version_number":   metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"is_referenceable": metadata.NullableBoolField("IsReferenceable", "is_referenceable"),
})
