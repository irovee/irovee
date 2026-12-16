package importjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_jobs"

var ResourceDefinition = metadata.BaseResource("ImportJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"project_id":          metadata.NullableStringField("ProjectID", "project_id"),
	"document_id":         metadata.NullableStringField("DocumentID", "document_id"),
	"format":              metadata.StringField("Format", "format", ""),
	"locale_mapping_json": metadata.JSONField("LocaleMappingJson", "locale_mapping_json"),
	"conflict_policy":     metadata.StringField("ConflictPolicy", "conflict_policy", ""),
	"requested_by":        metadata.NullableStringField("RequestedBy", "requested_by"),
	"started_at":          metadata.NullableTimeField("StartedAt", "started_at"),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
	"matched_count":       metadata.IntField("MatchedCount", "matched_count", "0"),
	"new_count":           metadata.IntField("NewCount", "new_count", "0"),
	"changed_count":       metadata.IntField("ChangedCount", "changed_count", "0"),
	"status":              metadata.StringField("Status", "status", ""),
})
