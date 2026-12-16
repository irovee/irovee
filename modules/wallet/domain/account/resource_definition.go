package account

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "accounts"

var ResourceDefinition = metadata.BaseResource("Account", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"available_minor": metadata.BigIntField("AvailableMinor", "available_minor", false),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"held_minor":      metadata.BigIntField("HeldMinor", "held_minor", false),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"program_id":      metadata.UUIDField("ProgramID", "program_id", false),
	"row_version":     metadata.IntField("RowVersion", "row_version", "1"),
	"status":          metadata.EnumField("Status", "status", []string{"active", "frozen", "closed"}),
	"subject_ref":     metadata.StringField("SubjectRef", "subject_ref", ""),
	"subject_type":    metadata.StringField("SubjectType", "subject_type", ""),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
