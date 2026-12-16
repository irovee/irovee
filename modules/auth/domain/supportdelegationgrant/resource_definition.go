package supportdelegationgrant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "support_delegation_grants"

var ResourceDefinition = metadata.BaseResource("SupportDelegationGrant", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"approved_by":      metadata.StringField("ApprovedBy", "approved_by", ""),
	"permissions_json": metadata.JSONField("PermissionsJson", "permissions_json"),
	"status":           metadata.StringField("Status", "status", ""),
	"expires_at":       metadata.TimeField("ExpiresAt", "expires_at"),
	"revoked_at":       metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"revoked_by":       metadata.NullableStringField("RevokedBy", "revoked_by"),
	"revoked_reason":   metadata.TextField("RevokedReason", "revoked_reason"),
})
