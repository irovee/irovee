package employeebankaccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_bank_accounts"

var ResourceDefinition = metadata.BaseResource("EmployeeBankAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"account_holder_name":      metadata.StringField("AccountHolderName", "account_holder_name", ""),
	"account_number_encrypted": metadata.TextField("AccountNumberEncrypted", "account_number_encrypted"),
	"account_number_hash":      metadata.NullableStringField("AccountNumberHash", "account_number_hash"),
	"account_type_id":          metadata.UUIDField("AccountTypeID", "account_type_id", true),
	"bank_branch_id":           metadata.UUIDField("BankBranchID", "bank_branch_id", true),
	"bank_code":                metadata.NullableStringField("BankCode", "bank_code"),
	"bank_id":                  metadata.UUIDField("BankID", "bank_id", true),
	"bank_name":                metadata.NullableStringField("BankName", "bank_name"),
	"branch_code":              metadata.NullableStringField("BranchCode", "branch_code"),
	"branch_name":              metadata.NullableStringField("BranchName", "branch_name"),
	"country_id":               metadata.UUIDField("CountryID", "country_id", false),
	"currency_id":              metadata.UUIDField("CurrencyID", "currency_id", false),
	"effective_from":           metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":             metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employment_id":            metadata.UUIDField("EmploymentID", "employment_id", false),
	"encryption_key_reference": metadata.StringField("EncryptionKeyReference", "encryption_key_reference", ""),
	"iban_encrypted":           metadata.TextField("IbanEncrypted", "iban_encrypted"),
	"iban_hash":                metadata.NullableStringField("IbanHash", "iban_hash"),
	"is_primary":               metadata.BoolField("IsPrimary", "is_primary", "true"),
	"masked_account_number":    metadata.StringField("MaskedAccountNumber", "masked_account_number", ""),
	"masked_iban":              metadata.NullableStringField("MaskedIban", "masked_iban"),
	"payment_percentage":       metadata.NumericField("PaymentPercentage", "payment_percentage", false),
	"routing_code":             metadata.NullableStringField("RoutingCode", "routing_code"),
	"routing_code_type":        metadata.NullableStringField("RoutingCodeType", "routing_code_type"),
	"status":                   metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"swift_bic":                metadata.NullableStringField("SwiftBic", "swift_bic"),
	"verification_method":      metadata.NullableStringField("VerificationMethod", "verification_method"),
	"verification_reference":   metadata.NullableStringField("VerificationReference", "verification_reference"),
	"verification_status":      metadata.EnumField("VerificationStatus", "verification_status", []string{"NOT_VERIFIED", "PENDING", "VERIFIED", "FAILED"}),
	"verified_at":              metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"verified_by":              metadata.UUIDField("VerifiedBy", "verified_by", true),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
