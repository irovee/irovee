package buybackelection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "buyback_elections"

var ResourceDefinition = metadata.BaseResource("BuybackElection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"holder_ref":      metadata.StringField("HolderRef", "holder_ref", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"offer_id":        metadata.UUIDField("OfferID", "offer_id", false),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"status":          metadata.EnumField("Status", "status", []string{"elected", "accepted", "rejected", "settled"}),
	"units_accepted":  metadata.NumericField("UnitsAccepted", "units_accepted", false),
	"units_offered":   metadata.NumericField("UnitsOffered", "units_offered", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
