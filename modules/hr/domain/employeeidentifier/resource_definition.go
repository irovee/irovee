package employeeidentifier

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_identifiers"

var ResourceDefinition = metadata.BaseResource("EmployeeIdentifier", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_id":                 metadata.UUIDField("EmployeeID", "employee_id", false),
	"expiry_date":                 metadata.NullableTimeField("ExpiryDate", "expiry_date"),
	"identifier_number_encrypted": metadata.TextField("IdentifierNumberEncrypted", "identifier_number_encrypted"),
	"identifier_number_hash":      metadata.NullableStringField("IdentifierNumberHash", "identifier_number_hash"),
	"identifier_type_id":          metadata.UUIDField("IdentifierTypeID", "identifier_type_id", false),
	"is_primary":                  metadata.BoolField("IsPrimary", "is_primary", "false"),
	"issued_date":                 metadata.NullableTimeField("IssuedDate", "issued_date"),
	"issuing_country_code":        metadata.NullableStringField("IssuingCountryCode", "issuing_country_code"),
	"masked_identifier":           metadata.StringField("MaskedIdentifier", "masked_identifier", ""),
	"verification_status_id":      metadata.UUIDField("VerificationStatusID", "verification_status_id", true),
	"verified_at":                 metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"verified_by":                 metadata.UUIDField("VerifiedBy", "verified_by", true),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
