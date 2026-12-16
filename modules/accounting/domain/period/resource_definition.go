package period

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "periods"

var ResourceDefinition = metadata.BaseResource("Period", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"accounting_book_id": metadata.TextField("AccountingBookID", "accounting_book_id"),
	"closed_at":          metadata.NullableTimeField("ClosedAt", "closed_at"),
	"code":               metadata.StringField("Code", "code", ""),
	"ends_on":            metadata.TimeField("EndsOn", "ends_on"),
	"name":               metadata.StringField("Name", "name", ""),
	"starts_on":          metadata.TimeField("StartsOn", "starts_on"),
	"status":             metadata.EnumField("Status", "status", []string{"future", "open", "soft_closed", "hard_closed"}),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
