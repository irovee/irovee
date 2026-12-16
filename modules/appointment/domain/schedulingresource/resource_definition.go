package schedulingresource

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "scheduling_resources"

var ResourceDefinition = metadata.BaseResource("SchedulingResource", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"active":        metadata.BoolField("Active", "active", "true"),
	"auth_user_id":  metadata.NullableStringField("AuthUserID", "auth_user_id"),
	"capacity":      metadata.IntField("Capacity", "capacity", "1"),
	"code":          metadata.StringField("Code", "code", ""),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"resource_type": metadata.EnumField("ResourceType", "resource_type", []string{"staff", "room", "equipment", "virtual"}),
	"timezone":      metadata.StringField("Timezone", "timezone", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
