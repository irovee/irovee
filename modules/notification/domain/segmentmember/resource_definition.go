package segmentmember

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "segment_members"

var ResourceDefinition = metadata.BaseResource("SegmentMember", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"segment_id": metadata.StringField("SegmentID", "segment_id", ""),
	"contact_id": metadata.StringField("ContactID", "contact_id", ""),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
})
