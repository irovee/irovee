package transactioncategory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transaction_categories"

var ResourceDefinition = metadata.BaseResource("TransactionCategory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"name":         metadata.StringField("Name", "name", ""),
	"kind":         metadata.StringField("Kind", "kind", ""),
	"parent_id":    metadata.NullableStringField("ParentID", "parent_id"),
	"color":        metadata.NullableStringField("Color", "color"),
	"icon":         metadata.NullableStringField("Icon", "icon"),
	"is_essential": metadata.BoolField("IsEssential", "is_essential", "false"),
	"status":       metadata.StringField("Status", "status", ""),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
})
