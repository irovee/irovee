package leadconversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lead_conversions"

var ResourceDefinition = metadata.BaseResource("LeadConversion", TableName, map[string]metadata.FieldDefinition{
	"legacy_id":            metadata.BigIntField("LegacyID", "legacy_id", true),
	"tenant_id":            metadata.LegacyTenantField(false),
	"lead_id":              metadata.StringField("LeadID", "lead_id", ""),
	"buyer_id":             metadata.StringField("BuyerID", "buyer_id", ""),
	"conversion_reference": metadata.StringField("ConversionReference", "conversion_reference", ""),
	"response_body":        metadata.JSONField("ResponseBody", "response_body"),
})
