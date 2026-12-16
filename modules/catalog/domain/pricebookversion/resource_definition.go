package pricebookversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "price_book_versions"

var ResourceDefinition = metadata.BaseResource("PriceBookVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"effective_from": metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"price_book_id":  metadata.UUIDField("PriceBookID", "price_book_id", false),
	"published_at":   metadata.NullableTimeField("PublishedAt", "published_at"),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
	"status":         metadata.EnumField("Status", "status", []string{"draft", "published", "superseded", "retired"}),
	"version_number": metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
