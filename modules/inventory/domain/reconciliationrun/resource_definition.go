package reconciliationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_runs"

var ResourceDefinition = metadata.BaseResource("ReconciliationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"item_binding_id":      metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"node_id":              metadata.UUIDField("NodeID", "node_id", false),
	"projected_on_hand":    metadata.NumericField("ProjectedOnHand", "projected_on_hand", false),
	"ledger_on_hand":       metadata.NumericField("LedgerOnHand", "ledger_on_hand", false),
	"projected_reserved":   metadata.NumericField("ProjectedReserved", "projected_reserved", false),
	"reservation_reserved": metadata.NumericField("ReservationReserved", "reservation_reserved", false),
	"status":               metadata.EnumField("Status", "status", []string{"matched", "failed"}),
	"evidence_digest":      metadata.StringField("EvidenceDigest", "evidence_digest", ""),
})
