package serviceresource

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "service_resources"

var ResourceDefinition = metadata.BaseResource("ServiceResource", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"priority":    metadata.IntField("Priority", "priority", "0"),
	"required":    metadata.BoolField("Required", "required", "true"),
	"resource_id": metadata.StringField("ResourceID", "resource_id", ""),
	"service_id":  metadata.StringField("ServiceID", "service_id", ""),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":  metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":  metadata.StringField("UpdatedBy", "updated_by", ""),
})
