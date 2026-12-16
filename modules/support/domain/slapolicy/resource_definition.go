package slapolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sla_policies"

var ResourceDefinition = metadata.BaseResource("SlaPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"code":               metadata.StringField("Code", "code", ""),
	"description":        metadata.TextField("Description", "description"),
	"metadata_json":      metadata.JSONField("MetadataJson", "metadata_json"),
	"name":               metadata.StringField("Name", "name", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
	"response_minutes":   metadata.NullableIntField("ResponseMinutes", "response_minutes"),
	"resolution_minutes": metadata.NullableIntField("ResolutionMinutes", "resolution_minutes"),
	"calendar_ref":       metadata.NullableStringField("CalendarRef", "calendar_ref"),
})
