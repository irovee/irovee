package statementitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "statement_items"

var ResourceDefinition = metadata.BaseResource("StatementItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"statement_id":          metadata.UUIDField("StatementID", "statement_id", true),
	"source_type":           metadata.NullableStringField("SourceType", "source_type"),
	"source_id":             metadata.UUIDField("SourceID", "source_id", true),
	"occurred_at":           metadata.NullableTimeField("OccurredAt", "occurred_at"),
	"debit_minor":           metadata.BigIntField("DebitMinor", "debit_minor", true),
	"credit_minor":          metadata.BigIntField("CreditMinor", "credit_minor", true),
	"running_balance_minor": metadata.BigIntField("RunningBalanceMinor", "running_balance_minor", true),
	"description":           metadata.TextField("Description", "description"),
})
