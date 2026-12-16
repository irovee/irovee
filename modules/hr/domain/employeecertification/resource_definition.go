package employeecertification

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_certifications"

var ResourceDefinition = metadata.BaseResource("EmployeeCertification", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"certificate_number":     metadata.NullableStringField("CertificateNumber", "certificate_number"),
	"certification_name":     metadata.NullableStringField("CertificationName", "certification_name"),
	"certification_type_id":  metadata.UUIDField("CertificationTypeID", "certification_type_id", true),
	"document_id":            metadata.UUIDField("DocumentID", "document_id", true),
	"employee_id":            metadata.UUIDField("EmployeeID", "employee_id", true),
	"expiry_date":            metadata.NullableTimeField("ExpiryDate", "expiry_date"),
	"issued_date":            metadata.NullableTimeField("IssuedDate", "issued_date"),
	"issuing_organization":   metadata.NullableStringField("IssuingOrganization", "issuing_organization"),
	"verification_status_id": metadata.UUIDField("VerificationStatusID", "verification_status_id", true),
	"verification_url":       metadata.NullableStringField("VerificationUrl", "verification_url"),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
