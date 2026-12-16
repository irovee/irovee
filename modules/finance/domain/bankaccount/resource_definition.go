package bankaccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "bank_accounts"

var ResourceDefinition = metadata.BaseResource("BankAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"account_mask":    metadata.StringField("AccountMask", "account_mask", ""),
	"bank_name":       metadata.StringField("BankName", "bank_name", ""),
	"code":            metadata.StringField("Code", "code", ""),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"legal_entity_id": metadata.TextField("LegalEntityID", "legal_entity_id"),
	"name":            metadata.StringField("Name", "name", ""),
	"secret_ref":      metadata.NullableStringField("SecretRef", "secret_ref"),
	"status":          metadata.EnumField("Status", "status", []string{"pending", "active", "suspended", "closed"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
