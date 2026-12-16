package reminderpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reminder_policies"

var ResourceDefinition = metadata.BaseResource("ReminderPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"active":         metadata.BoolField("Active", "active", "true"),
	"channel":        metadata.EnumField("Channel", "channel", []string{"email", "sms", "push", "whatsapp"}),
	"minutes_before": metadata.IntField("MinutesBefore", "minutes_before", "60"),
	"name":           metadata.StringField("Name", "name", ""),
	"service_id":     metadata.NullableStringField("ServiceID", "service_id"),
	"template_key":   metadata.StringField("TemplateKey", "template_key", ""),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
