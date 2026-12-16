package bank

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "banks"

var ResourceDefinition = metadata.BaseResource("Bank", TableName, map[string]metadata.FieldDefinition{
	"code":             metadata.StringField("Code", "code", ""),
	"country_code":     metadata.StringField("CountryCode", "country_code", ""),
	"is_active":        metadata.BoolField("IsActive", "is_active", "true"),
	"name":             metadata.StringField("Name", "name", ""),
	"swift_bic":        metadata.NullableStringField("SwiftBic", "swift_bic"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"country_id":       metadata.UUIDField("CountryID", "country_id", false),
	"last_verified_at": metadata.NullableTimeField("LastVerifiedAt", "last_verified_at"),
	"source_reference": metadata.NullableStringField("SourceReference", "source_reference"),
	"source_system":    metadata.NullableStringField("SourceSystem", "source_system"),
})
