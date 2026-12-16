package presentationversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "presentation_versions"

var ResourceDefinition = metadata.BaseResource("PresentationVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"auth_receipt_digest":   metadata.StringField("AuthReceiptDigest", "auth_receipt_digest", ""),
	"billing_evidence_ref":  metadata.StringField("BillingEvidenceRef", "billing_evidence_ref", ""),
	"brand_snapshot_id":     metadata.UUIDField("BrandSnapshotID", "brand_snapshot_id", false),
	"command_id":            metadata.UUIDField("CommandID", "command_id", false),
	"domain_allocation_ids": metadata.JSONField("DomainAllocationIds", "domain_allocation_ids"),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref": metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"site_id":     metadata.UUIDField("SiteID", "site_id", false),
	"version":     metadata.BigIntField("Version", "version", false),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
