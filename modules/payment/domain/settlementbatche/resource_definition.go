package settlementbatche

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "settlement_batches"

var ResourceDefinition = metadata.BaseResource("SettlementBatche", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"command_id":              metadata.UUIDField("CommandID", "command_id", false),
	"provider_account_ref":    metadata.StringField("ProviderAccountRef", "provider_account_ref", ""),
	"provider_settlement_ref": metadata.StringField("ProviderSettlementRef", "provider_settlement_ref", ""),
	"window_start":            metadata.TimeField("WindowStart", "window_start"),
	"window_end":              metadata.TimeField("WindowEnd", "window_end"),
	"settled_at":              metadata.TimeField("SettledAt", "settled_at"),
	"currency_code":           metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":       metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"gross_minor":             metadata.BigIntField("GrossMinor", "gross_minor", false),
	"fee_minor":               metadata.BigIntField("FeeMinor", "fee_minor", false),
	"refund_minor":            metadata.BigIntField("RefundMinor", "refund_minor", false),
	"net_minor":               metadata.BigIntField("NetMinor", "net_minor", false),
	"record_count":            metadata.BigIntField("RecordCount", "record_count", false),
	"result_digest":           metadata.StringField("ResultDigest", "result_digest", ""),
	"source_digest":           metadata.StringField("SourceDigest", "source_digest", ""),
	"status":                  metadata.EnumField("Status", "status", []string{"reconciled"}),
	"attempt_count":           metadata.IntField("AttemptCount", "attempt_count", ""),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
})
