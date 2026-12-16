package studentadmission

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "student_admissions"

var ResourceDefinition = metadata.BaseResource("StudentAdmission", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"admission_academic_year_id":  metadata.UUIDField("AdmissionAcademicYearID", "admission_academic_year_id", false),
	"admission_application_id":    metadata.UUIDField("AdmissionApplicationID", "admission_application_id", true),
	"admission_date":              metadata.TimeField("AdmissionDate", "admission_date"),
	"admission_number":            metadata.StringField("AdmissionNumber", "admission_number", ""),
	"admission_sequence":          metadata.NullableIntField("AdmissionSequence", "admission_sequence"),
	"admission_source_id":         metadata.UUIDField("AdmissionSourceID", "admission_source_id", true),
	"admission_type_id":           metadata.UUIDField("AdmissionTypeID", "admission_type_id", true),
	"admitted_grade_level_id":     metadata.UUIDField("AdmittedGradeLevelID", "admitted_grade_level_id", false),
	"campus_id":                   metadata.UUIDField("CampusID", "campus_id", true),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"fee_category_id":             metadata.UUIDField("FeeCategoryID", "fee_category_id", true),
	"previous_board_id":           metadata.UUIDField("PreviousBoardID", "previous_board_id", true),
	"previous_grade_level":        metadata.NullableStringField("PreviousGradeLevel", "previous_grade_level"),
	"previous_school_name":        metadata.NullableStringField("PreviousSchoolName", "previous_school_name"),
	"scholarship_category_id":     metadata.UUIDField("ScholarshipCategoryID", "scholarship_category_id", true),
	"school_id":                   metadata.UUIDField("SchoolID", "school_id", false),
	"status":                      metadata.EnumField("Status", "status", []string{"PENDING", "ACTIVE", "WITHDRAWN", "REJECTED"}),
	"student_category_id":         metadata.UUIDField("StudentCategoryID", "student_category_id", true),
	"student_id":                  metadata.UUIDField("StudentID", "student_id", false),
	"transfer_certificate_number": metadata.NullableStringField("TransferCertificateNumber", "transfer_certificate_number"),
	"version":                     metadata.BigIntField("Version", "version", false),
	"withdrawal_date":             metadata.NullableTimeField("WithdrawalDate", "withdrawal_date"),
	"withdrawal_reason_id":        metadata.UUIDField("WithdrawalReasonID", "withdrawal_reason_id", true),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
