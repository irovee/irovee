package pickupauthorization

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "pickup_authorizations"

var ResourceDefinition = metadata.BaseResource("PickupAuthorization", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"authorized_guardian_id": metadata.UUIDField("AuthorizedGuardianID", "authorized_guardian_id", true),
	"authorized_name":        metadata.StringField("AuthorizedName", "authorized_name", ""),
	"authorized_phone":       metadata.NullableStringField("AuthorizedPhone", "authorized_phone"),
	"expires_at":             metadata.TimeField("ExpiresAt", "expires_at"),
	"granted_at":             metadata.NullableTimeField("GrantedAt", "granted_at"),
	"granting_guardian_id":   metadata.UUIDField("GrantingGuardianID", "granting_guardian_id", false),
	"relationship_type_id":   metadata.UUIDField("RelationshipTypeID", "relationship_type_id", true),
	"revoked_at":             metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"school_id":              metadata.UUIDField("SchoolID", "school_id", false),
	"starts_at":              metadata.TimeField("StartsAt", "starts_at"),
	"status":                 metadata.EnumField("Status", "status", []string{"ACTIVE", "USED", "EXPIRED", "REVOKED"}),
	"student_id":             metadata.UUIDField("StudentID", "student_id", false),
	"version":                metadata.BigIntField("Version", "version", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
