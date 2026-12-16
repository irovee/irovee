package subscriptionamendment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscription_amendments"

var ResourceDefinition = metadata.BaseResource("SubscriptionAmendment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"change_type":                 metadata.EnumField("ChangeType", "change_type", []string{"renewal", "upgrade", "downgrade"}),
	"command_id":                  metadata.UUIDField("CommandID", "command_id", false),
	"effective_at":                metadata.TimeField("EffectiveAt", "effective_at"),
	"preserve_excess_data":        metadata.BoolField("PreserveExcessData", "preserve_excess_data", "true"),
	"prior_entitlement_snapshot":  metadata.JSONField("PriorEntitlementSnapshot", "prior_entitlement_snapshot"),
	"prior_offer_version_ref":     metadata.UUIDField("PriorOfferVersionRef", "prior_offer_version_ref", false),
	"status":                      metadata.EnumField("Status", "status", []string{"scheduled", "applied", "cancelled"}),
	"subscription_id":             metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"target_entitlement_snapshot": metadata.JSONField("TargetEntitlementSnapshot", "target_entitlement_snapshot"),
	"target_offer_version_ref":    metadata.UUIDField("TargetOfferVersionRef", "target_offer_version_ref", false),
})
