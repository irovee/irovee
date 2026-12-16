package member

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "members"

var ResourceDefinition = metadata.BaseResource("Member", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"joined_at":     metadata.TimeField("JoinedAt", "joined_at"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"program_id":    metadata.UUIDField("ProgramID", "program_id", false),
	"status":        metadata.EnumField("Status", "status", []string{"active", "suspended", "closed"}),
	"subject_ref":   metadata.StringField("SubjectRef", "subject_ref", ""),
	"subject_type":  metadata.StringField("SubjectType", "subject_type", ""),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
