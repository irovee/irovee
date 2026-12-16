package mergerecord

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "merge_records"

var ResourceDefinition = metadata.BaseResource("MergeRecord", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"winner_customer_id": metadata.UUIDField("WinnerCustomerID", "winner_customer_id", false),
	"loser_customer_id":  metadata.UUIDField("LoserCustomerID", "loser_customer_id", false),
	"decision_id":        metadata.UUIDField("DecisionID", "decision_id", false),
	"evidence_digest":    metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"merged_by":          metadata.TextField("MergedBy", "merged_by"),
	"merged_at":          metadata.TimeField("MergedAt", "merged_at"),
})
