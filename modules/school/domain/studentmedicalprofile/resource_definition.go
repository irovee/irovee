package studentmedicalprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "student_medical_profiles"

var ResourceDefinition = metadata.BaseResource("StudentMedicalProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"blood_group_id":          metadata.UUIDField("BloodGroupID", "blood_group_id", true),
	"effective_from":          metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":            metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"emergency_notes":         metadata.TextField("EmergencyNotes", "emergency_notes"),
	"primary_physician_name":  metadata.NullableStringField("PrimaryPhysicianName", "primary_physician_name"),
	"primary_physician_phone": metadata.NullableStringField("PrimaryPhysicianPhone", "primary_physician_phone"),
	"status":                  metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"student_id":              metadata.UUIDField("StudentID", "student_id", false),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
