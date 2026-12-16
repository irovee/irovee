package leaveledgerentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "leave_ledger_entries"

var ResourceDefinition = metadata.BaseResource("LeaveLedgerEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"amount":           metadata.NumericField("Amount", "amount", false),
	"calculation_json": metadata.JSONField("CalculationJson", "calculation_json"),
	"effective_date":   metadata.TimeField("EffectiveDate", "effective_date"),
	"entry_type":       metadata.EnumField("EntryType", "entry_type", []string{"accrual", "carryover", "consumption", "adjustment", "expiry", "reversal"}),
	"idempotency_key":  metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"leave_type_id":    metadata.StringField("LeaveTypeID", "leave_type_id", ""),
	"person_id":        metadata.StringField("PersonID", "person_id", ""),
	"policy_snapshot":  metadata.JSONField("PolicySnapshot", "policy_snapshot"),
	"source_id":        metadata.NullableStringField("SourceID", "source_id"),
	"source_type":      metadata.EnumField("SourceType", "source_type", []string{"accrual_run", "leave_request", "administrator", "carryover_run", "system"}),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
