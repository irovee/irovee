package academicaudit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "academic_audits"

var ResourceDefinition = metadata.BaseResource("AcademicAudit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"action":        metadata.StringField("Action", "action", ""),
	"actor_id":      metadata.UUIDField("ActorID", "actor_id", false),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"resource_id":   metadata.UUIDField("ResourceID", "resource_id", false),
	"resource_type": metadata.StringField("ResourceType", "resource_type", ""),
	"school_id":     metadata.UUIDField("SchoolID", "school_id", false),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
