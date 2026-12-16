package activity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "activities"

var ResourceDefinition = metadata.BaseResource("Activity", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"activity_type":    metadata.EnumField("ActivityType", "activity_type", []string{"call", "email", "meeting", "message", "demo", "other"}),
	"details":          metadata.TextField("Details", "details"),
	"direction":        metadata.EnumField("Direction", "direction", []string{"inbound", "outbound", "internal"}),
	"duration_minutes": metadata.IntField("DurationMinutes", "duration_minutes", "0"),
	"external_ref":     metadata.NullableStringField("ExternalRef", "external_ref"),
	"metadata_json":    metadata.JSONField("MetadataJson", "metadata_json"),
	"occurred_at":      metadata.TimeField("OccurredAt", "occurred_at"),
	"outcome":          metadata.NullableStringField("Outcome", "outcome"),
	"owner_id":         metadata.UUIDField("OwnerID", "owner_id", true),
	"subject":          metadata.StringField("Subject", "subject", ""),
	"subject_id":       metadata.StringField("SubjectID", "subject_id", ""),
	"subject_type":     metadata.EnumField("SubjectType", "subject_type", []string{"account", "contact", "lead", "opportunity"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":  metadata.UUIDField("OrganizationID", "organization_id", false),
})
