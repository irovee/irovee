package plan

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "plans"

var ResourceDefinition = metadata.BaseResource("Plan", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"catalog_product_id": metadata.UUIDField("CatalogProductID", "catalog_product_id", false),
	"description":        metadata.TextField("Description", "description"),
	"name":               metadata.StringField("Name", "name", ""),
	"plan_key":           metadata.StringField("PlanKey", "plan_key", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
