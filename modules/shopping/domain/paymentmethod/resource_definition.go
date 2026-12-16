package paymentmethod

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_methods"

var ResourceDefinition = metadata.BaseResource("PaymentMethod", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	"store_id":  metadata.StringField("StoreID", "store_id", ""),
	// legacy: carried-over customer_id (descriptor/reference, not a scope discriminator).
	"customer_id":  metadata.LegacyCarried(metadata.NullableStringField("CustomerID", "customer_id")),
	"type":         metadata.StringField("Type", "type", ""),
	"provider":     metadata.StringField("Provider", "provider", ""),
	"last4":        metadata.NullableStringField("Last4", "last4"),
	"exp_month":    metadata.NullableIntField("ExpMonth", "exp_month"),
	"exp_year":     metadata.NullableIntField("ExpYear", "exp_year"),
	"fingerprint":  metadata.NullableStringField("Fingerprint", "fingerprint"),
	"external_ref": metadata.NullableStringField("ExternalRef", "external_ref"),
	"is_default":   metadata.BoolField("IsDefault", "is_default", "false"),
	"active":       metadata.BoolField("Active", "active", "true"),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
})
