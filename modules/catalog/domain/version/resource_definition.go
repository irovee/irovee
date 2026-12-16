package version

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "versions"

var ResourceDefinition = metadata.BaseResource("Version", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"approval_required":    metadata.BoolField("ApprovalRequired", "approval_required", "false"),
	"catalog_id":           metadata.UUIDField("CatalogID", "catalog_id", false),
	"effective_from":       metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":         metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"published_at":         metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":         metadata.UUIDField("PublishedBy", "published_by", true),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"status":               metadata.EnumField("Status", "status", []string{"draft", "validating", "validation_failed", "ready", "approval_pending", "approved", "publishing", "published", "failed", "cancelled", "superseded"}),
	"version_number":       metadata.IntField("VersionNumber", "version_number", ""),
	"workflow_instance_id": metadata.UUIDField("WorkflowInstanceID", "workflow_instance_id", true),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
