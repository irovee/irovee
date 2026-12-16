package numbersequence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "number_sequences"

var ResourceDefinition = metadata.BaseResource("NumberSequence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"kind":       metadata.StringField("Kind", "kind", ""),
	"next_value": metadata.BigIntField("NextValue", "next_value", false),
})
