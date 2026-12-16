package grievance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "grievances"

var ResourceDefinition = metadata.BaseResource("Grievance", TableName, map[string]metadata.FieldDefinition{
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":        metadata.LegacyTenantField(false),
	"citizen_id":       metadata.NullableStringField("CitizenID", "citizen_id"),
	"category":         metadata.StringField("Category", "category", ""),
	"subject":          metadata.StringField("Subject", "subject", ""),
	"description":      metadata.NullableStringField("Description", "description"),
	"status":           metadata.EnumField("Status", "status", []string{"open", "triaged", "assigned", "in_progress", "resolved", "closed", "reopened", "rejected", "archived"}),
	"severity":         metadata.EnumField("Severity", "severity", []string{"low", "medium", "high", "critical"}),
	"channel":          metadata.EnumField("Channel", "channel", []string{"web", "mobile", "kiosk", "office", "phone", "email"}),
	"assigned_to":      metadata.NullableStringField("AssignedTo", "assigned_to"),
	"resolved_at":      metadata.NullableStringField("ResolvedAt", "resolved_at"),
	"reference_number": metadata.StringField("ReferenceNumber", "reference_number", ""),
})
