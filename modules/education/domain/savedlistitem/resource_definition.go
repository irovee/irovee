package savedlistitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "saved_list_items"

var ResourceDefinition = metadata.BaseResource("SavedListItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"saved_list_id": metadata.StringField("SavedListID", "saved_list_id", ""),
	"learner_id":    metadata.StringField("LearnerID", "learner_id", ""),
	"content_type":  metadata.StringField("ContentType", "content_type", ""),
	"content_id":    metadata.StringField("ContentID", "content_id", ""),
	"display_order": metadata.IntField("DisplayOrder", "display_order", "0"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
