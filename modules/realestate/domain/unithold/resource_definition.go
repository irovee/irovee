package unithold

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "unit_holds"

var ResourceDefinition = metadata.BaseResource("UnitHold", TableName, map[string]metadata.FieldDefinition{
	"created_by":               metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":               metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":                metadata.LegacyTenantField(false),
	"unit_id":                  metadata.StringField("UnitID", "unit_id", ""),
	"project_id":               metadata.StringField("ProjectID", "project_id", ""),
	"buyer_id":                 metadata.NullableStringField("BuyerID", "buyer_id"),
	"lead_id":                  metadata.NullableStringField("LeadID", "lead_id"),
	"status":                   metadata.EnumField("Status", "status", []string{"active", "expired", "released", "converted"}),
	"expires_at":               metadata.StringField("ExpiresAt", "expires_at", ""),
	"converted_reservation_id": metadata.NullableStringField("ConvertedReservationID", "converted_reservation_id"),
})
