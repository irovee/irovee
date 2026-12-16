package reconciliationitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_items"

var ResourceDefinition = metadata.BaseResource("ReconciliationItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"reconciliation_run_id": metadata.UUIDField("ReconciliationRunID", "reconciliation_run_id", false),
	"order_id":              metadata.UUIDField("OrderID", "order_id", true),
	"finding_type":          metadata.StringField("FindingType", "finding_type", ""),
	"expected_json":         metadata.JSONField("ExpectedJson", "expected_json"),
	"actual_json":           metadata.JSONField("ActualJson", "actual_json"),
	"status":                metadata.EnumField("Status", "status", []string{"open", "resolved", "waived"}),
	"resolution_ref":        metadata.NullableStringField("ResolutionRef", "resolution_ref"),
})
