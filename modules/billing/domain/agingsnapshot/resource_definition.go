package agingsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "aging_snapshots"

var ResourceDefinition = metadata.BaseResource("AgingSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"billing_account_ref": metadata.NullableStringField("BillingAccountRef", "billing_account_ref"),
	"currency_code":       metadata.NullableStringField("CurrencyCode", "currency_code"),
	"as_of_date":          metadata.NullableTimeField("AsOfDate", "as_of_date"),
	"current_minor":       metadata.BigIntField("CurrentMinor", "current_minor", true),
	"days_1_30_minor":     metadata.BigIntField("Days130Minor", "days_1_30_minor", true),
	"days_31_60_minor":    metadata.BigIntField("Days3160Minor", "days_31_60_minor", true),
	"days_61_90_minor":    metadata.BigIntField("Days6190Minor", "days_61_90_minor", true),
	"days_over_90_minor":  metadata.BigIntField("DaysOver90Minor", "days_over_90_minor", true),
	"total_due_minor":     metadata.BigIntField("TotalDueMinor", "total_due_minor", true),
	"source_digest":       metadata.NullableStringField("SourceDigest", "source_digest"),
	"status":              metadata.NullableStringField("Status", "status"),
})
