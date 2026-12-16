package creditfactapplication

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "credit_fact_applications"

var ResourceDefinition = metadata.BaseResource("CreditFactApplication", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"credit_note_id":   metadata.UUIDField("CreditNoteID", "credit_note_id", false),
	"original_fact_id": metadata.UUIDField("OriginalFactID", "original_fact_id", false),
	"original_line_id": metadata.UUIDField("OriginalLineID", "original_line_id", false),
	"amount_minor":     metadata.BigIntField("AmountMinor", "amount_minor", false),
})
