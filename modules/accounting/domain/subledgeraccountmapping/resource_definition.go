package subledgeraccountmapping

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subledger_account_mappings"

var ResourceDefinition = metadata.BaseResource("SubledgerAccountMapping", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"source_stream_id": metadata.UUIDField("SourceStreamID", "source_stream_id", false),
	"account_ref":      metadata.StringField("AccountRef", "account_ref", ""),
	"account_id":       metadata.UUIDField("AccountID", "account_id", false),
	"effective_from":   metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
	"version":          metadata.BigIntField("Version", "version", false),
})
