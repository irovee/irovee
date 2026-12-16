package partnercontinuityevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_continuity_evidence"

var ResourceDefinition = metadata.BaseResource("PartnerContinuityEvidence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"command_id":   metadata.UUIDField("CommandID", "command_id", false),
	"evidence_ref": metadata.StringField("EvidenceRef", "evidence_ref", ""),
	"customer_ref": metadata.UUIDField("CustomerRef", "customer_ref", false),
	"action":       metadata.StringField("Action", "action", ""),
	// legacy: carried-over source_partner_ref (descriptor/reference, not a scope discriminator).
	"source_partner_ref": metadata.LegacyCarried(metadata.StringField("SourcePartnerRef", "source_partner_ref", "")),
	// legacy: carried-over target_partner_ref (descriptor/reference, not a scope discriminator).
	"target_partner_ref": metadata.LegacyCarried(metadata.StringField("TargetPartnerRef", "target_partner_ref", "")),
	"status":             metadata.StringField("Status", "status", ""),
	"data_preserved":     metadata.BoolField("DataPreserved", "data_preserved", ""),
	"brand_digest":       metadata.StringField("BrandDigest", "brand_digest", ""),
	"domain_digest":      metadata.StringField("DomainDigest", "domain_digest", ""),
	"evidence_digest":    metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"committed_at":       metadata.TimeField("CommittedAt", "committed_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
})
