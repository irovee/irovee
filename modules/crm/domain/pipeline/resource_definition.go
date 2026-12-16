package pipeline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "pipelines"

var ResourceDefinition = metadata.BaseResource("Pipeline", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"description":     metadata.TextField("Description", "description"),
	"is_default":      metadata.BoolField("IsDefault", "is_default", "false"),
	"name":            metadata.StringField("Name", "name", ""),
	"revision":        metadata.BigIntField("Revision", "revision", false),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
