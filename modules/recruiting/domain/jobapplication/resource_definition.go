package jobapplication

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "job_applications"

var ResourceDefinition = metadata.BaseResource("JobApplication", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"application_number": metadata.StringField("ApplicationNumber", "application_number", ""),
	"applied_at":         metadata.NullableTimeField("AppliedAt", "applied_at"),
	"candidate_id":       metadata.StringField("CandidateID", "candidate_id", ""),
	"metadata_json":      metadata.JSONField("MetadataJson", "metadata_json"),
	"notes":              metadata.TextField("Notes", "notes"),
	"posting_id":         metadata.NullableStringField("PostingID", "posting_id"),
	"rating":             metadata.NullableIntField("Rating", "rating"),
	"requisition_id":     metadata.StringField("RequisitionID", "requisition_id", ""),
	"stage":              metadata.EnumField("Stage", "stage", []string{"applied", "screening", "interview", "offer", "hired", "rejected", "withdrawn"}),
	"status":             metadata.EnumField("Status", "status", []string{"active", "on_hold", "closed", "archived"}),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
