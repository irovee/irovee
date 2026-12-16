package jobfamily

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "job_families"

var ResourceDefinition = metadata.BaseResource("JobFamily", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"code":                 metadata.StringField("Code", "code", ""),
	"description":          metadata.TextField("Description", "description"),
	"effective_from":       metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":         metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"family_level":         metadata.IntField("FamilyLevel", "family_level", "0"),
	"name":                 metadata.StringField("Name", "name", ""),
	"parent_job_family_id": metadata.UUIDField("ParentJobFamilyID", "parent_job_family_id", true),
	"path":                 metadata.NullableStringField("Path", "path"),
	"sort_order":           metadata.IntField("SortOrder", "sort_order", "0"),
	"status":               metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":              metadata.BigIntField("Version", "version", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
