package projection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "projections"

var ResourceDefinition = metadata.BaseResource("Projection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"dataset_id":          metadata.StringField("DatasetID", "dataset_id", ""),
	"expires_at":          metadata.TimeField("ExpiresAt", "expires_at"),
	"query_hash":          metadata.StringField("QueryHash", "query_hash", ""),
	"query_json":          metadata.JSONField("QueryJson", "query_json"),
	"refreshed_at":        metadata.TimeField("RefreshedAt", "refreshed_at"),
	"result_json":         metadata.JSONField("ResultJson", "result_json"),
	"row_count":           metadata.BigIntField("RowCount", "row_count", false),
	"source_generated_at": metadata.NullableTimeField("SourceGeneratedAt", "source_generated_at"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
