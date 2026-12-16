package task

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tasks"

var ResourceDefinition = metadata.BaseResource("Task", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"automation_rule_id": metadata.NullableStringField("AutomationRuleID", "automation_rule_id"),
	"completed_at":       metadata.NullableTimeField("CompletedAt", "completed_at"),
	"description":        metadata.TextField("Description", "description"),
	"due_at":             metadata.NullableTimeField("DueAt", "due_at"),
	"owner_id":           metadata.UUIDField("OwnerID", "owner_id", false),
	"priority":           metadata.EnumField("Priority", "priority", []string{"low", "normal", "high", "urgent"}),
	"revision":           metadata.BigIntField("Revision", "revision", false),
	"status":             metadata.EnumField("Status", "status", []string{"open", "in_progress", "completed", "cancelled", "archived"}),
	"subject_id":         metadata.StringField("SubjectID", "subject_id", ""),
	"subject_type":       metadata.EnumField("SubjectType", "subject_type", []string{"account", "contact", "lead", "opportunity"}),
	"title":              metadata.StringField("Title", "title", ""),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":    metadata.UUIDField("OrganizationID", "organization_id", false),
})
