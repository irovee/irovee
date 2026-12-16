package recurringjournal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "recurring_journals"

var ResourceDefinition = metadata.BaseResource("RecurringJournal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"accounting_book_id": metadata.UUIDField("AccountingBookID", "accounting_book_id", false),
	"code":               metadata.StringField("Code", "code", ""),
	"description":        metadata.TextField("Description", "description"),
	"schedule_ref":       metadata.StringField("ScheduleRef", "schedule_ref", ""),
	"next_run_at":        metadata.NullableTimeField("NextRunAt", "next_run_at"),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "paused", "retired"}),
	"version":            metadata.BigIntField("Version", "version", false),
})
