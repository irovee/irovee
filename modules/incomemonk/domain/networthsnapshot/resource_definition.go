package networthsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "net_worth_snapshots"

var ResourceDefinition = metadata.BaseResource("NetWorthSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"snapshot_date":     metadata.StringField("SnapshotDate", "snapshot_date", ""),
	"assets_cents":      metadata.BigIntField("AssetsCents", "assets_cents", false),
	"liabilities_cents": metadata.BigIntField("LiabilitiesCents", "liabilities_cents", false),
	"net_worth_cents":   metadata.BigIntField("NetWorthCents", "net_worth_cents", false),
	"currency_code":     metadata.StringField("CurrencyCode", "currency_code", ""),
	"notes":             metadata.NullableStringField("Notes", "notes"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
})
