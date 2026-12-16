package promotionadjustment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "promotion_adjustments"

var ResourceDefinition = metadata.BaseResource("PromotionAdjustment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"decision_id":  metadata.UUIDField("DecisionID", "decision_id", false),
	"cart_line_id": metadata.StringField("CartLineID", "cart_line_id", ""),
	"amount_minor": metadata.BigIntField("AmountMinor", "amount_minor", false),
	"reason_code":  metadata.StringField("ReasonCode", "reason_code", ""),
})
