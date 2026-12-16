package settlementbatchline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "settlement_batch_lines"

var ResourceDefinition = metadata.BaseResource("SettlementBatchLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"settlement_id":          metadata.UUIDField("SettlementID", "settlement_id", false),
	"provider_line_ref":      metadata.StringField("ProviderLineRef", "provider_line_ref", ""),
	"line_type":              metadata.EnumField("LineType", "line_type", []string{"capture", "refund", "fee"}),
	"provider_operation_ref": metadata.StringField("ProviderOperationRef", "provider_operation_ref", ""),
	"amount_minor":           metadata.BigIntField("AmountMinor", "amount_minor", false),
	"source_digest":          metadata.StringField("SourceDigest", "source_digest", ""),
})
