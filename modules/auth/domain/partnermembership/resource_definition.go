package partnermembership

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_memberships"

var ResourceDefinition = metadata.BaseResource("PartnerMembership", TableName, map[string]metadata.FieldDefinition{
	"principal_type": metadata.StringField("PrincipalType", "principal_type", ""),
	"principal_id":   metadata.UUIDField("PrincipalID", "principal_id", false),
	"email":          metadata.NullableStringField("Email", "email"),
	"role":           metadata.StringField("Role", "role", ""),
	"status":         metadata.StringField("Status", "status", ""),
	"activated_at":   metadata.NullableTimeField("ActivatedAt", "activated_at"),
	"revoked_at":     metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"revoked_by":     metadata.NullableStringField("RevokedBy", "revoked_by"),
	"revoked_reason": metadata.TextField("RevokedReason", "revoked_reason"),
})
