package erppartnercapabilityinstallation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "erp_partner_capability_installations"

var ResourceDefinition = metadata.BaseResource("ErpPartnerCapabilityInstallation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"activated_at":      metadata.NullableTimeField("ActivatedAt", "activated_at"),
	"capabilities":      metadata.JSONField("Capabilities", "capabilities"),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"limits":            metadata.JSONField("Limits", "limits"),
	"offer_version_ref": metadata.UUIDField("OfferVersionRef", "offer_version_ref", false),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":     metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"revision_id":     metadata.UUIDField("RevisionID", "revision_id", true),
	"snapshot_digest": metadata.StringField("SnapshotDigest", "snapshot_digest", ""),
	"status":          metadata.EnumField("Status", "status", []string{"active", "superseded", "suspended"}),
	"subscription_id": metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"supersedes_id":   metadata.UUIDField("SupersedesID", "supersedes_id", true),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
