package tenant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenants"

var ResourceDefinition = metadata.BaseResource("Tenant", TableName, map[string]metadata.FieldDefinition{
	"created_by":              metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":              metadata.NullableStringField("UpdatedBy", "updated_by"),
	"name":                    metadata.StringField("Name", "name", ""),
	"slug":                    metadata.StringField("Slug", "slug", ""),
	"description":             metadata.TextField("Description", "description"),
	"active":                  metadata.BoolField("Active", "active", "true"),
	"app_id":                  metadata.UUIDField("AppID", "app_id", false),
	"deletion_retention_days": metadata.IntField("DeletionRetentionDays", "deletion_retention_days", "15"),
	"access_state":            metadata.TextField("AccessState", "access_state"),
	"sales_blocked":           metadata.BoolField("SalesBlocked", "sales_blocked", "false"),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
