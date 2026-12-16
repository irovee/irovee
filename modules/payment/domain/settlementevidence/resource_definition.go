package settlementevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "settlement_evidence"

var ResourceDefinition = metadata.BaseResource("SettlementEvidence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"command_id":           metadata.UUIDField("CommandID", "command_id", false),
	"provider_account_ref": metadata.StringField("ProviderAccountRef", "provider_account_ref", ""),
	"window_start":         metadata.TimeField("WindowStart", "window_start"),
	"window_end":           metadata.TimeField("WindowEnd", "window_end"),
	"record_count":         metadata.BigIntField("RecordCount", "record_count", false),
	"result_digest":        metadata.StringField("ResultDigest", "result_digest", ""),
	"status":               metadata.EnumField("Status", "status", []string{"reconciled"}),
	"reconciled_at":        metadata.TimeField("ReconciledAt", "reconciled_at"),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
})
