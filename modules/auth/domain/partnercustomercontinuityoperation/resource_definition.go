package partnercustomercontinuityoperation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_customer_continuity_operations"

var ResourceDefinition = metadata.BaseResource("PartnerCustomerContinuityOperation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"command_id": metadata.UUIDField("CommandID", "command_id", false),
	"action":     metadata.TextField("Action", "action"),
	// legacy: carried-over target_partner_id (descriptor/reference, not a scope discriminator).
	"target_partner_id": metadata.LegacyCarried(metadata.UUIDField("TargetPartnerID", "target_partner_id", true)),
	"evidence_ref":      metadata.TextField("EvidenceRef", "evidence_ref"),
	"reason":            metadata.TextField("Reason", "reason"),
	"resulting_status":  metadata.TextField("ResultingStatus", "resulting_status"),
	// legacy: carried-over resulting_partner_id (descriptor/reference, not a scope discriminator).
	"resulting_partner_id": metadata.LegacyCarried(metadata.UUIDField("ResultingPartnerID", "resulting_partner_id", false)),
	"sales_blocked":        metadata.BoolField("SalesBlocked", "sales_blocked", ""),
	"created_by":           metadata.TextField("CreatedBy", "created_by"),
})
