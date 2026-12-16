package onboardingrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "onboarding_runs"

var ResourceDefinition = metadata.BaseResource("OnboardingRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"source_document_ref": metadata.StringField("SourceDocumentRef", "source_document_ref", ""),
	"source_checksum":     metadata.StringField("SourceChecksum", "source_checksum", ""),
	"ai_release_ref":      metadata.NullableStringField("AiReleaseRef", "ai_release_ref"),
	"input_mapping_json":  metadata.JSONField("InputMappingJson", "input_mapping_json"),
	"accepted_count":      metadata.IntField("AcceptedCount", "accepted_count", "0"),
	"rejected_count":      metadata.IntField("RejectedCount", "rejected_count", "0"),
	"completion_digest":   metadata.NullableStringField("CompletionDigest", "completion_digest"),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
	"status":              metadata.EnumField("Status", "status", []string{"pending", "processing", "review", "completed", "failed"}),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":      metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":      metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
