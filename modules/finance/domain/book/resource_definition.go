package book

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "books"

var ResourceDefinition = metadata.BaseResource("Book", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"is_primary":      metadata.BoolField("IsPrimary", "is_primary", "false"),
	"legal_entity_id": metadata.TextField("LegalEntityID", "legal_entity_id"),
	"name":            metadata.StringField("Name", "name", ""),
	"standard":        metadata.EnumField("Standard", "standard", []string{"ifrs", "ind_as", "local", "management"}),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "active", "closed", "archived"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
