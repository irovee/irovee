package jobprofileversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "job_profile_versions"

var ResourceDefinition = metadata.BaseResource("JobProfileVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"checksum":                   metadata.NullableStringField("Checksum", "checksum"),
	"education_requirements":     metadata.TextField("EducationRequirements", "education_requirements"),
	"effective_from":             metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":               metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"experience_requirements":    metadata.TextField("ExperienceRequirements", "experience_requirements"),
	"job_id":                     metadata.UUIDField("JobID", "job_id", false),
	"published_at":               metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":               metadata.UUIDField("PublishedBy", "published_by", true),
	"qualification_requirements": metadata.TextField("QualificationRequirements", "qualification_requirements"),
	"responsibilities":           metadata.TextField("Responsibilities", "responsibilities"),
	"revision_number":            metadata.IntField("RevisionNumber", "revision_number", "1"),
	"status":                     metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "ARCHIVED"}),
	"summary":                    metadata.TextField("Summary", "summary"),
	"version":                    metadata.BigIntField("Version", "version", false),
	"version_number":             metadata.IntField("VersionNumber", "version_number", ""),
	"working_conditions":         metadata.TextField("WorkingConditions", "working_conditions"),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
