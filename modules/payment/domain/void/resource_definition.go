package void

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "voids"

var ResourceDefinition = metadata.BaseResource("Void", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"command_id":             metadata.UUIDField("CommandID", "command_id", false),
	"authorization_id":       metadata.UUIDField("AuthorizationID", "authorization_id", false),
	"payment_id":             metadata.UUIDField("PaymentID", "payment_id", false),
	"provider_operation_ref": metadata.NullableStringField("ProviderOperationRef", "provider_operation_ref"),
	"status":                 metadata.EnumField("Status", "status", []string{"succeeded", "failed", "unknown"}),
	"reason_code":            metadata.StringField("ReasonCode", "reason_code", ""),
	"voided_at":              metadata.TimeField("VoidedAt", "voided_at"),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
})
