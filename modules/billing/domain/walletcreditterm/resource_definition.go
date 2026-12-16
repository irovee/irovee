package walletcreditterm

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "wallet_credit_terms"

var ResourceDefinition = metadata.BaseResource("WalletCreditTerm", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"credit_minor":       metadata.BigIntField("CreditMinor", "credit_minor", false),
	"currency":           metadata.StringField("Currency", "currency", ""),
	"plan_version_id":    metadata.UUIDField("PlanVersionID", "plan_version_id", false),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"term_kind":          metadata.EnumField("TermKind", "term_kind", []string{"monthly", "daily", "weekly"}),
	"wallet_program_ref": metadata.UUIDField("WalletProgramRef", "wallet_program_ref", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
