package codekritiexamversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_versions"

var ResourceDefinition = metadata.BaseResource("CodekritiExamVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"content_sha256": metadata.StringField("ContentSha256", "content_sha256", ""),
	"exam_id":        metadata.StringField("ExamID", "exam_id", ""),
	"manifest":       metadata.JSONField("Manifest", "manifest"),
	"published_at":   metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":   metadata.NullableStringField("PublishedBy", "published_by"),
	"status":         metadata.EnumField("Status", "status", []string{"draft", "in_review", "approved", "published", "superseded", "withdrawn"}),
	"version_number": metadata.IntField("VersionNumber", "version_number", ""),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
