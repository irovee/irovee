package bankbranche

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "bank_branches"

var ResourceDefinition = metadata.BaseResource("BankBranche", TableName, map[string]metadata.FieldDefinition{
	"address_id":        metadata.NullableStringField("AddressID", "address_id"),
	"bank_id":           metadata.TextField("BankID", "bank_id"),
	"branch_code":       metadata.StringField("BranchCode", "branch_code", ""),
	"ifsc_code":         metadata.NullableStringField("IfscCode", "ifsc_code"),
	"is_active":         metadata.BoolField("IsActive", "is_active", "true"),
	"micr_code":         metadata.NullableStringField("MicrCode", "micr_code"),
	"name":              metadata.StringField("Name", "name", ""),
	"routing_code":      metadata.NullableStringField("RoutingCode", "routing_code"),
	"swift_bic":         metadata.NullableStringField("SwiftBic", "swift_bic"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"country_id":        metadata.UUIDField("CountryID", "country_id", false),
	"last_verified_at":  metadata.NullableTimeField("LastVerifiedAt", "last_verified_at"),
	"routing_code_type": metadata.NullableStringField("RoutingCodeType", "routing_code_type"),
	"source_reference":  metadata.NullableStringField("SourceReference", "source_reference"),
	"source_system":     metadata.NullableStringField("SourceSystem", "source_system"),
})
