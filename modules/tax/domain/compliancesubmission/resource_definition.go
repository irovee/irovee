package compliancesubmission

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "compliance_submissions"

var ResourceDefinition = metadata.BaseResource("ComplianceSubmission", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"idempotency_key":       metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"payload_hash":          metadata.StringField("PayloadHash", "payload_hash", ""),
	"provider_account_code": metadata.StringField("ProviderAccountCode", "provider_account_code", ""),
	"provider":              metadata.EnumField("Provider", "provider", []string{"cleartax"}),
	"status":                metadata.EnumField("Status", "status", []string{"pending", "succeeded", "failed", "unknown"}),
	"irn":                   metadata.NullableStringField("Irn", "irn"),
	"ack_no":                metadata.BigIntField("AckNo", "ack_no", true),
	"ack_dt":                metadata.NullableStringField("AckDt", "ack_dt"),
	"document_status":       metadata.NullableStringField("DocumentStatus", "document_status"),
	"errors":                metadata.JSONField("Errors", "errors"),
	"last_error":            metadata.NullableStringField("LastError", "last_error"),
})
