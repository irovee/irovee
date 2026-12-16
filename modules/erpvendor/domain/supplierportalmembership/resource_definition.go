package supplierportalmembership

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_portal_memberships"

var ResourceDefinition = metadata.BaseResource("SupplierPortalMembership", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"status":         metadata.StringField("Status", "status", ""),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref": metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref": metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":    metadata.UUIDField("SupplierID", "supplier_id", false),
	"principal_ref":  metadata.StringField("PrincipalRef", "principal_ref", ""),
	"role_ref":       metadata.StringField("RoleRef", "role_ref", ""),
	"scope_json":     metadata.JSONField("ScopeJson", "scope_json"),
	"valid_from":     metadata.TimeField("ValidFrom", "valid_from"),
	"valid_until":    metadata.NullableTimeField("ValidUntil", "valid_until"),
	"auth_grant_ref": metadata.StringField("AuthGrantRef", "auth_grant_ref", ""),
	"revoked_at":     metadata.NullableTimeField("RevokedAt", "revoked_at"),
})
