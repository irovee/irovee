package application

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "applications"

var ResourceDefinition = metadata.BaseResource("Application", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"application_key":    metadata.StringField("ApplicationKey", "application_key", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"application_type":   metadata.StringField("ApplicationType", "application_type", ""),
	"owner_module":       metadata.NullableStringField("OwnerModule", "owner_module"),
	"repository_ref":     metadata.NullableStringField("RepositoryRef", "repository_ref"),
	"current_version_id": metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"status":             metadata.StringField("Status", "status", ""),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
