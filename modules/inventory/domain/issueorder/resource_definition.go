package issueorder

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "issue_orders"

var ResourceDefinition = metadata.BaseResource("IssueOrder", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"issue_number":  metadata.StringField("IssueNumber", "issue_number", ""),
	"node_id":       metadata.UUIDField("NodeID", "node_id", false),
	"source_module": metadata.NullableStringField("SourceModule", "source_module"),
	"source_type":   metadata.NullableStringField("SourceType", "source_type"),
	"source_id":     metadata.UUIDField("SourceID", "source_id", true),
	"issue_type":    metadata.StringField("IssueType", "issue_type", ""),
	"required_at":   metadata.NullableTimeField("RequiredAt", "required_at"),
	"priority":      metadata.IntField("Priority", "priority", "0"),
	"status":        metadata.EnumField("Status", "status", []string{"open", "in_progress", "completed", "cancelled"}),
	"completed_at":  metadata.NullableTimeField("CompletedAt", "completed_at"),
	"row_version":   metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", true),
})
