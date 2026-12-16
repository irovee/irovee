package importrowerror

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_row_errors"

var ResourceDefinition = metadata.BaseResource("ImportRowError", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"field":           metadata.NullableStringField("Field", "field"),
	"import_job_id":   metadata.StringField("ImportJobID", "import_job_id", ""),
	"message":         metadata.TextField("Message", "message"),
	"row_data":        metadata.JSONField("RowData", "row_data"),
	"row_number":      metadata.BigIntField("RowNumber", "row_number", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
