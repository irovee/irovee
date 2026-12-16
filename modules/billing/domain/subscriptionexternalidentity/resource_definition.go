package subscriptionexternalidentity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscription_external_identities"

var ResourceDefinition = metadata.BaseResource("SubscriptionExternalIdentity", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"created_by": metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by": metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
