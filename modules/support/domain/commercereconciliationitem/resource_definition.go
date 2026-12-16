package commercereconciliationitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_reconciliation_items"

var ResourceDefinition = metadata.BaseResource("CommerceReconciliationItem", TableName, map[string]metadata.FieldDefinition{
	"source_event_id": metadata.UUIDField("SourceEventID", "source_event_id", false),
	"tenant_id":       metadata.LegacyTenantField(false),
	"resource_ref":    metadata.TextField("ResourceRef", "resource_ref"),
	"code":            metadata.TextField("Code", "code"),
	"expected":        metadata.TextField("Expected", "expected"),
	"observed":        metadata.TextField("Observed", "observed"),
	"recorded_at":     metadata.TimeField("RecordedAt", "recorded_at"),
})
