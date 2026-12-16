package savedlist

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "saved_lists"

var ResourceDefinition = metadata.BaseResource("SavedList", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"learner_id":    metadata.StringField("LearnerID", "learner_id", ""),
	"name":          metadata.StringField("Name", "name", ""),
	"description":   metadata.TextField("Description", "description"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
