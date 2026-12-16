package applicationversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "application_versions"

var ResourceDefinition = metadata.BaseResource("ApplicationVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"application_id":           metadata.StringField("ApplicationID", "application_id", ""),
	"version":                  metadata.StringField("Version", "version", ""),
	"source_commit_hash":       metadata.NullableStringField("SourceCommitHash", "source_commit_hash"),
	"source_extraction_run_id": metadata.NullableStringField("SourceExtractionRunID", "source_extraction_run_id"),
	"schema_contract_version":  metadata.NullableStringField("SchemaContractVersion", "schema_contract_version"),
	"status":                   metadata.StringField("Status", "status", ""),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
})
