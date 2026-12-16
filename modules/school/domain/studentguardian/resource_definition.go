package studentguardian

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "student_guardians"

var ResourceDefinition = metadata.BaseResource("StudentGuardian", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"can_consent":               metadata.BoolField("CanConsent", "can_consent", "false"),
	"can_pick_up":               metadata.BoolField("CanPickUp", "can_pick_up", "false"),
	"can_receive_notifications": metadata.BoolField("CanReceiveNotifications", "can_receive_notifications", "true"),
	"can_view_academics":        metadata.BoolField("CanViewAcademics", "can_view_academics", "true"),
	"can_view_finance":          metadata.BoolField("CanViewFinance", "can_view_finance", "false"),
	"effective_from":            metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":              metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"emergency_priority":        metadata.NullableIntField("EmergencyPriority", "emergency_priority"),
	"guardian_id":               metadata.UUIDField("GuardianID", "guardian_id", false),
	"has_legal_custody":         metadata.BoolField("HasLegalCustody", "has_legal_custody", "false"),
	"is_emergency_contact":      metadata.BoolField("IsEmergencyContact", "is_emergency_contact", "false"),
	"is_primary":                metadata.BoolField("IsPrimary", "is_primary", "false"),
	"relationship_type_id":      metadata.UUIDField("RelationshipTypeID", "relationship_type_id", false),
	"revoked_at":                metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"student_id":                metadata.UUIDField("StudentID", "student_id", false),
	"verification_status":       metadata.EnumField("VerificationStatus", "verification_status", []string{"PENDING", "VERIFIED", "REJECTED"}),
	"verified_at":               metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"version":                   metadata.BigIntField("Version", "version", false),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
