package exportjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "export_jobs"

var ResourceDefinition = metadata.BaseResource("ExportJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"project_id":      metadata.NullableStringField("ProjectID", "project_id"),
	"assignment_id":   metadata.NullableStringField("AssignmentID", "assignment_id"),
	"release_id":      metadata.NullableStringField("ReleaseID", "release_id"),
	"locale_ids_json": metadata.JSONField("LocaleIdsJson", "locale_ids_json"),
	"format":          metadata.StringField("Format", "format", ""),
	"filter_json":     metadata.JSONField("FilterJson", "filter_json"),
	"requested_by":    metadata.NullableStringField("RequestedBy", "requested_by"),
	"requested_at":    metadata.TimeField("RequestedAt", "requested_at"),
	"document_id":     metadata.NullableStringField("DocumentID", "document_id"),
	"unit_count":      metadata.IntField("UnitCount", "unit_count", "0"),
	"checksum":        metadata.NullableStringField("Checksum", "checksum"),
	"status":          metadata.StringField("Status", "status", ""),
})
