package tagassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tag_assignments"

var ResourceDefinition = metadata.BaseResource("TagAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"subject_id":      metadata.StringField("SubjectID", "subject_id", ""),
	"subject_type":    metadata.EnumField("SubjectType", "subject_type", []string{"account", "contact", "lead", "opportunity"}),
	"tag_id":          metadata.StringField("TagID", "tag_id", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
