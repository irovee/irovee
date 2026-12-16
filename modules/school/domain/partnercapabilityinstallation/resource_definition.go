package partnercapabilityinstallation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_capability_installations"

var ResourceDefinition = metadata.BaseResource("PartnerCapabilityInstallation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"capabilities":      metadata.JSONField("Capabilities", "capabilities"),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"limits":            metadata.JSONField("Limits", "limits"),
	"offer_version_ref": metadata.UUIDField("OfferVersionRef", "offer_version_ref", false),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":     metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"snapshot_digest": metadata.StringField("SnapshotDigest", "snapshot_digest", ""),
	"status":          metadata.EnumField("Status", "status", []string{"active", "suspended"}),
	"subscription_id": metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"activated_at":    metadata.NullableTimeField("ActivatedAt", "activated_at"),
	"revision_id":     metadata.UUIDField("RevisionID", "revision_id", true),
	"supersedes_id":   metadata.UUIDField("SupersedesID", "supersedes_id", true),
})
