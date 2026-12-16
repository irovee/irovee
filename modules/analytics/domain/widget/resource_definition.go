package widget

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "widgets"

var ResourceDefinition = metadata.BaseResource("Widget", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"dashboard_id":  metadata.StringField("DashboardID", "dashboard_id", ""),
	"dataset_id":    metadata.StringField("DatasetID", "dataset_id", ""),
	"display_json":  metadata.JSONField("DisplayJson", "display_json"),
	"query_json":    metadata.JSONField("QueryJson", "query_json"),
	"revision":      metadata.BigIntField("Revision", "revision", false),
	"sort_order":    metadata.IntField("SortOrder", "sort_order", "0"),
	"status":        metadata.EnumField("Status", "status", []string{"active", "hidden", "archived"}),
	"title":         metadata.StringField("Title", "title", ""),
	"visualization": metadata.EnumField("Visualization", "visualization", []string{"metric", "table", "bar", "line", "area", "pie", "funnel"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
