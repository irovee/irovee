package extractionrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extraction_runs"

var ResourceDefinition = metadata.BaseResource("ExtractionRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"application_version_id": metadata.NullableStringField("ApplicationVersionID", "application_version_id"),
	"profile_id":             metadata.StringField("ProfileID", "profile_id", ""),
	"source_commit_id":       metadata.NullableStringField("SourceCommitID", "source_commit_id"),
	"source_document_ref":    metadata.NullableStringField("SourceDocumentRef", "source_document_ref"),
	"started_at":             metadata.TimeField("StartedAt", "started_at"),
	"completed_at":           metadata.NullableTimeField("CompletedAt", "completed_at"),
	"discovered_count":       metadata.IntField("DiscoveredCount", "discovered_count", "0"),
	"new_count":              metadata.IntField("NewCount", "new_count", "0"),
	"changed_count":          metadata.IntField("ChangedCount", "changed_count", "0"),
	"orphan_count":           metadata.IntField("OrphanCount", "orphan_count", "0"),
	"status":                 metadata.StringField("Status", "status", ""),
})
