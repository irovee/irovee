package importerror

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_errors"

var ResourceDefinition = metadata.BaseResource("ImportError", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"job_id":         metadata.StringField("JobID", "job_id", ""),
	"path_ref":       metadata.NullableStringField("PathRef", "path_ref"),
	"line_ref":       metadata.NullableIntField("LineRef", "line_ref"),
	"field_path":     metadata.NullableStringField("FieldPath", "field_path"),
	"error_code":     metadata.NullableStringField("ErrorCode", "error_code"),
	"severity":       metadata.StringField("Severity", "severity", ""),
	"message":        metadata.TextField("Message", "message"),
	"raw_value_hash": metadata.NullableStringField("RawValueHash", "raw_value_hash"),
})
