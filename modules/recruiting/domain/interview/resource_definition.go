package interview

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "interviews"

var ResourceDefinition = metadata.BaseResource("Interview", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"application_id": metadata.StringField("ApplicationID", "application_id", ""),
	"completed_at":   metadata.NullableTimeField("CompletedAt", "completed_at"),
	"feedback":       metadata.TextField("Feedback", "feedback"),
	"interview_type": metadata.EnumField("InterviewType", "interview_type", []string{"screening", "technical", "managerial", "hr", "panel", "other"}),
	"interviewer":    metadata.NullableStringField("Interviewer", "interviewer"),
	"metadata_json":  metadata.JSONField("MetadataJson", "metadata_json"),
	"round":          metadata.StringField("Round", "round", ""),
	"scheduled_at":   metadata.NullableTimeField("ScheduledAt", "scheduled_at"),
	"score":          metadata.NullableIntField("Score", "score"),
	"status":         metadata.EnumField("Status", "status", []string{"scheduled", "completed", "cancelled", "no_show", "archived"}),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
