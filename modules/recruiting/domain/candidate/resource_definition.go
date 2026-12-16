package candidate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "candidates"

var ResourceDefinition = metadata.BaseResource("Candidate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"candidate_number": metadata.StringField("CandidateNumber", "candidate_number", ""),
	"email":            metadata.StringField("Email", "email", ""),
	"metadata_json":    metadata.JSONField("MetadataJson", "metadata_json"),
	"name":             metadata.StringField("Name", "name", ""),
	"phone":            metadata.NullableStringField("Phone", "phone"),
	"profile_json":     metadata.JSONField("ProfileJson", "profile_json"),
	"resume_url":       metadata.NullableStringField("ResumeUrl", "resume_url"),
	"source":           metadata.EnumField("Source", "source", []string{"direct", "referral", "agency", "job_board", "internal", "other"}),
	"status":           metadata.EnumField("Status", "status", []string{"new", "active", "hired", "rejected", "withdrawn", "archived"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
