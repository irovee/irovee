package dataset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "datasets"

var ResourceDefinition = metadata.BaseResource("Dataset", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"code":                     metadata.StringField("Code", "code", ""),
	"connection_id":            metadata.StringField("ConnectionID", "connection_id", ""),
	"default_query_json":       metadata.JSONField("DefaultQueryJson", "default_query_json"),
	"dimensions_json":          metadata.JSONField("DimensionsJson", "dimensions_json"),
	"measures_json":            metadata.JSONField("MeasuresJson", "measures_json"),
	"mode":                     metadata.EnumField("Mode", "mode", []string{"connector", "projection"}),
	"name":                     metadata.StringField("Name", "name", ""),
	"refresh_interval_seconds": metadata.IntField("RefreshIntervalSeconds", "refresh_interval_seconds", "900"),
	"remote_dataset":           metadata.StringField("RemoteDataset", "remote_dataset", ""),
	"revision":                 metadata.BigIntField("Revision", "revision", false),
	"status":                   metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "error"}),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
})
