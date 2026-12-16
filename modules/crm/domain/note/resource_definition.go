package note

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "notes"

var ResourceDefinition = metadata.BaseResource("Note", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"body":            metadata.TextField("Body", "body"),
	"is_pinned":       metadata.BoolField("IsPinned", "is_pinned", "false"),
	"owner_id":        metadata.UUIDField("OwnerID", "owner_id", false),
	"subject_id":      metadata.StringField("SubjectID", "subject_id", ""),
	"subject_type":    metadata.EnumField("SubjectType", "subject_type", []string{"account", "contact", "lead", "opportunity"}),
	"title":           metadata.NullableStringField("Title", "title"),
	"visibility":      metadata.EnumField("Visibility", "visibility", []string{"private", "team", "tenant"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
