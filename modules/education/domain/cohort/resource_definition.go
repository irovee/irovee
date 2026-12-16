package cohort

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cohorts"

var ResourceDefinition = metadata.BaseResource("Cohort", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"description":   metadata.TextField("Description", "description"),
	"ends_at":       metadata.NullableTimeField("EndsAt", "ends_at"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"slug":          metadata.StringField("Slug", "slug", ""),
	"starts_at":     metadata.NullableTimeField("StartsAt", "starts_at"),
	"status":        metadata.EnumField("Status", "status", []string{"active", "archived"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
