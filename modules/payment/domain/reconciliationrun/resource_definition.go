package reconciliationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_runs"

var ResourceDefinition = metadata.BaseResource("ReconciliationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"provider_account_id":   metadata.StringField("ProviderAccountID", "provider_account_id", ""),
	"provider_account_code": metadata.StringField("ProviderAccountCode", "provider_account_code", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"started_at":            metadata.TimeField("StartedAt", "started_at"),
	"completed_at":          metadata.NullableTimeField("CompletedAt", "completed_at"),
})
