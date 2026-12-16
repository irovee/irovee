package foldermember

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "folder_members"

var ResourceDefinition = metadata.BaseResource("FolderMember", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"folder_id":      metadata.UUIDField("FolderID", "folder_id", false),
	"record_id":      metadata.UUIDField("RecordID", "record_id", false),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":         metadata.StringField("Status", "status", ""),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
})
