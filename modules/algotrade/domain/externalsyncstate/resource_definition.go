package externalsyncstate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "external_sync_states"

var ResourceDefinition = metadata.BaseResource("ExternalSyncState", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"data":       metadata.JSONField("Data", "data"),
	"status":     metadata.StringField("Status", "status", ""),
	"created_by": metadata.TextField("CreatedBy", "created_by"),
	"updated_by": metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"import_key": metadata.TextField("ImportKey", "import_key"),
})
