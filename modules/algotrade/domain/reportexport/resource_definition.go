package reportexport

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "report_exports"

var ResourceDefinition = metadata.BaseResource("ReportExport", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"data":       metadata.JSONField("Data", "data"),
	"status":     metadata.StringField("Status", "status", ""),
	"created_by": metadata.TextField("CreatedBy", "created_by"),
	"updated_by": metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
