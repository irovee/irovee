package productvariant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_variants"

var ResourceDefinition = metadata.BaseResource("ProductVariant", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"code":                         metadata.StringField("Code", "code", ""),
	"current_draft_version_id":     metadata.UUIDField("CurrentDraftVersionID", "current_draft_version_id", true),
	"current_published_version_id": metadata.UUIDField("CurrentPublishedVersionID", "current_published_version_id", true),
	"is_default":                   metadata.BoolField("IsDefault", "is_default", "false"),
	"product_id":                   metadata.UUIDField("ProductID", "product_id", false),
	"row_version":                  metadata.BigIntField("RowVersion", "row_version", false),
	"status":                       metadata.EnumField("Status", "status", []string{"active", "retired"}),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
