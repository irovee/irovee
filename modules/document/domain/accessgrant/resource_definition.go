package accessgrant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "access_grants"

var ResourceDefinition = metadata.BaseResource("AccessGrant", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"record_id":       metadata.UUIDField("RecordID", "record_id", false),
	"principal_type":  metadata.StringField("PrincipalType", "principal_type", ""),
	"principal_ref":   metadata.StringField("PrincipalRef", "principal_ref", ""),
	"permission_code": metadata.StringField("PermissionCode", "permission_code", ""),
	"purpose_code":    metadata.NullableStringField("PurposeCode", "purpose_code"),
	"effective_from":  metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":    metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"revoked_at":      metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"revoked_by":      metadata.UUIDField("RevokedBy", "revoked_by", true),
	"status":          metadata.StringField("Status", "status", ""),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
})
