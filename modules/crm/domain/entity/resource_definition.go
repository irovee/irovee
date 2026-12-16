package entity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "entities"

var ResourceDefinition = metadata.BaseResource("Entity", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"entity_type":   metadata.StringField("EntityType", "entity_type", ""),
	"entity_id":     metadata.StringField("EntityID", "entity_id", ""),
	"display_label": metadata.NullableStringField("DisplayLabel", "display_label"),
	"record_status": metadata.EnumField("RecordStatus", "record_status", []string{"ACTIVE", "INACTIVE", "ARCHIVED"}),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
