package supportcase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cases"

var ResourceDefinition = metadata.BaseResource("SupportCase", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"case_number":         metadata.StringField("CaseNumber", "case_number", ""),
	"case_type_id":        metadata.UUIDField("CaseTypeID", "case_type_id", false),
	"requester_ref_id":    metadata.UUIDField("RequesterRefID", "requester_ref_id", true),
	"queue_id":            metadata.UUIDField("QueueID", "queue_id", true),
	"subject":             metadata.StringField("Subject", "subject", ""),
	"description":         metadata.TextField("Description", "description"),
	"priority":            metadata.StringField("Priority", "priority", ""),
	"status":              metadata.StringField("Status", "status", ""),
	"source_channel":      metadata.StringField("SourceChannel", "source_channel", ""),
	"external_dedupe_key": metadata.StringField("ExternalDedupeKey", "external_dedupe_key", ""),
	"resolved_at":         metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"resolution_code":     metadata.NullableStringField("ResolutionCode", "resolution_code"),
	"version":             metadata.BigIntField("Version", "version", false),
})
