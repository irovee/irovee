package project

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "projects"

var ResourceDefinition = metadata.BaseResource("Project", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"project_key":                 metadata.StringField("ProjectKey", "project_key", ""),
	"name":                        metadata.StringField("Name", "name", ""),
	"description":                 metadata.TextField("Description", "description"),
	"source_locale_id":            metadata.NullableStringField("SourceLocaleID", "source_locale_id"),
	"project_type":                metadata.StringField("ProjectType", "project_type", ""),
	"workflow_profile_id":         metadata.NullableStringField("WorkflowProfileID", "workflow_profile_id"),
	"current_settings_version_id": metadata.NullableStringField("CurrentSettingsVersionID", "current_settings_version_id"),
	"status":                      metadata.StringField("Status", "status", ""),
	"row_version":                 metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":                  metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                  metadata.StringField("UpdatedBy", "updated_by", ""),
})
