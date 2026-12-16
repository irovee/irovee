package group

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "groups"

var ResourceDefinition = metadata.BaseResource("Group", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"description": metadata.NullableStringField("Description", "description"),
	"name":        metadata.StringField("Name", "name", ""),
	"status":      metadata.EnumField("Status", "status", []string{"active", "suspended", "retired"}),
	"version":     metadata.IntField("Version", "version", "1"),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
