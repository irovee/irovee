package application

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "applications"

var ResourceDefinition = metadata.BaseResource("Application", TableName, map[string]metadata.FieldDefinition{
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":        metadata.LegacyTenantField(false),
	"citizen_id":       metadata.StringField("CitizenID", "citizen_id", ""),
	"service_id":       metadata.StringField("ServiceID", "service_id", ""),
	"reference_number": metadata.StringField("ReferenceNumber", "reference_number", ""),
	"status":           metadata.EnumField("Status", "status", []string{"submitted", "under_review", "returned_for_correction", "approved", "rejected", "withdrawn", "expired", "fulfilled", "closed", "archived"}),
	"priority":         metadata.EnumField("Priority", "priority", []string{"low", "normal", "high", "urgent"}),
	"submitted_at":     metadata.StringField("SubmittedAt", "submitted_at", ""),
	"due_at":           metadata.NullableStringField("DueAt", "due_at"),
	"payload":          metadata.TextField("Payload", "payload"),
	"notes":            metadata.NullableStringField("Notes", "notes"),
})
