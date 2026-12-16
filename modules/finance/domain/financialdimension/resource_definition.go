package financialdimension

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "financial_dimensions"

var ResourceDefinition = metadata.BaseResource("FinancialDimension", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"active":              metadata.BoolField("Active", "active", "true"),
	"code":                metadata.StringField("Code", "code", ""),
	"dimension_type":      metadata.EnumField("DimensionType", "dimension_type", []string{"cost_center", "department", "project", "product", "region", "channel", "custom"}),
	"name":                metadata.StringField("Name", "name", ""),
	"required_on_posting": metadata.BoolField("RequiredOnPosting", "required_on_posting", "false"),
	"value_schema":        metadata.JSONField("ValueSchema", "value_schema"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
