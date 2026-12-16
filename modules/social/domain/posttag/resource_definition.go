package posttag

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "post_tags"

var ResourceDefinition = metadata.BaseResource("PostTag", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"post_id":    metadata.StringField("PostID", "post_id", ""),
	"tag_id":     metadata.StringField("TagID", "tag_id", ""),
	"status":     metadata.StringField("Status", "status", ""),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
})
