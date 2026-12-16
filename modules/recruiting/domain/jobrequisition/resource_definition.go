package jobrequisition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "job_requisitions"

var ResourceDefinition = metadata.BaseResource("JobRequisition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"department_id":   metadata.NullableStringField("DepartmentID", "department_id"),
	"description":     metadata.TextField("Description", "description"),
	"designation_id":  metadata.NullableStringField("DesignationID", "designation_id"),
	"employment_type": metadata.EnumField("EmploymentType", "employment_type", []string{"full_time", "part_time", "contract", "internship", "temporary"}),
	"headcount":       metadata.IntField("Headcount", "headcount", "1"),
	"location":        metadata.NullableStringField("Location", "location"),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"priority":        metadata.EnumField("Priority", "priority", []string{"low", "normal", "high", "urgent"}),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "open", "on_hold", "filled", "cancelled", "archived"}),
	"title":           metadata.StringField("Title", "title", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
