package settlement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "settlements"

var ResourceDefinition = metadata.BaseResource("Settlement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"provider_account_id":    metadata.StringField("ProviderAccountID", "provider_account_id", ""),
	"provider_account_code":  metadata.StringField("ProviderAccountCode", "provider_account_code", ""),
	"provider_settlement_id": metadata.StringField("ProviderSettlementID", "provider_settlement_id", ""),
	"status":                 metadata.StringField("Status", "status", ""),
	"settled_at":             metadata.TimeField("SettledAt", "settled_at"),
})
