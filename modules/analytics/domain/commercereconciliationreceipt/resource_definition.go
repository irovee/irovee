package commercereconciliationreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_reconciliation_receipts"

var ResourceDefinition = metadata.BaseResource("CommerceReconciliationReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"kind":          metadata.EnumField("Kind", "kind", []string{"query", "rebuild"}),
	"actor_id":      metadata.TextField("ActorID", "actor_id"),
	"request_id":    metadata.TextField("RequestID", "request_id"),
	"input_digest":  metadata.StringField("InputDigest", "input_digest", ""),
	"result_digest": metadata.StringField("ResultDigest", "result_digest", ""),
	"fact_count":    metadata.IntField("FactCount", "fact_count", ""),
	"metric_count":  metadata.IntField("MetricCount", "metric_count", ""),
	"recorded_at":   metadata.TimeField("RecordedAt", "recorded_at"),
})
