package satisfactionsurvey

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "satisfaction_surveys"

var ResourceDefinition = metadata.BaseResource("SatisfactionSurvey", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"case_id":         metadata.UUIDField("CaseID", "case_id", false),
	"template_ref":    metadata.StringField("TemplateRef", "template_ref", ""),
	"recipient_token": metadata.StringField("RecipientToken", "recipient_token", ""),
	"status":          metadata.StringField("Status", "status", ""),
	"expires_at":      metadata.TimeField("ExpiresAt", "expires_at"),
	"version":         metadata.BigIntField("Version", "version", false),
})
