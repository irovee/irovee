package ownershiptype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "ownership_types"

var ResourceDefinition = metadata.BaseResource("OwnershipType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"code":                 metadata.StringField("Code", "code", ""),
	"name":                 metadata.StringField("Name", "name", ""),
	"title_holder_type":    metadata.NullableStringField("TitleHolderType", "title_holder_type"),
	"accounting_treatment": metadata.NullableStringField("AccountingTreatment", "accounting_treatment"),
	"status":               metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", true),
})
