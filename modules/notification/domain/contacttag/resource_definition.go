package contacttag

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "contact_tags"

var ResourceDefinition = metadata.BaseResource("ContactTag", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"audience_id": metadata.StringField("AudienceID", "audience_id", ""),
	"contact_id":  metadata.StringField("ContactID", "contact_id", ""),
	"tag_id":      metadata.StringField("TagID", "tag_id", ""),
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
})
