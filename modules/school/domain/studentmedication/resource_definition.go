package studentmedication

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "student_medications"

var ResourceDefinition = metadata.BaseResource("StudentMedication", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"dosage":          metadata.NullableStringField("Dosage", "dosage"),
	"ends_on":         metadata.NullableTimeField("EndsOn", "ends_on"),
	"instructions":    metadata.TextField("Instructions", "instructions"),
	"medication_name": metadata.StringField("MedicationName", "medication_name", ""),
	"starts_on":       metadata.TimeField("StartsOn", "starts_on"),
	"status":          metadata.EnumField("Status", "status", []string{"ACTIVE", "COMPLETED", "DISCONTINUED"}),
	"student_id":      metadata.UUIDField("StudentID", "student_id", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
