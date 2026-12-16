package statementrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "statement_runs"

var ResourceDefinition = metadata.BaseResource("StatementRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"statement_definition_id": metadata.UUIDField("StatementDefinitionID", "statement_definition_id", false),
	"fiscal_period_id":        metadata.UUIDField("FiscalPeriodID", "fiscal_period_id", false),
	"as_of_date":              metadata.TimeField("AsOfDate", "as_of_date"),
	"ledger_checkpoint_ref":   metadata.UUIDField("LedgerCheckpointRef", "ledger_checkpoint_ref", false),
	"parameters_json":         metadata.JSONField("ParametersJson", "parameters_json"),
	"result_json":             metadata.JSONField("ResultJson", "result_json"),
	"result_digest":           metadata.StringField("ResultDigest", "result_digest", ""),
	"status":                  metadata.EnumField("Status", "status", []string{"generated", "certified", "superseded"}),
	"generated_by":            metadata.StringField("GeneratedBy", "generated_by", ""),
	"generated_at":            metadata.TimeField("GeneratedAt", "generated_at"),
	"certified_by":            metadata.NullableStringField("CertifiedBy", "certified_by"),
	"certified_at":            metadata.NullableTimeField("CertifiedAt", "certified_at"),
})
