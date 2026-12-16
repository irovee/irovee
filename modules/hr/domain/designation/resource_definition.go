package designation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "designations"

var ResourceDefinition = metadata.BaseResource("Designation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"code":           metadata.StringField("Code", "code", ""),
	"description":    metadata.TextField("Description", "description"),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"grade_id":       metadata.UUIDField("GradeID", "grade_id", true),
	"job_id":         metadata.UUIDField("JobID", "job_id", true),
	"metadata_json":  metadata.JSONField("MetadataJson", "metadata_json"),
	"name":           metadata.StringField("Name", "name", ""),
	"status":         metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
