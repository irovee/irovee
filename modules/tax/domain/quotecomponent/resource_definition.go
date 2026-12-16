package quotecomponent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quote_components"

var ResourceDefinition = metadata.BaseResource("QuoteComponent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"quote_line_id":     metadata.UUIDField("QuoteLineID", "quote_line_id", false),
	"code":              metadata.StringField("Code", "code", ""),
	"jurisdiction_ref":  metadata.StringField("JurisdictionRef", "jurisdiction_ref", ""),
	"rate_basis_points": metadata.BigIntField("RateBasisPoints", "rate_basis_points", false),
	"amount_minor":      metadata.BigIntField("AmountMinor", "amount_minor", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
})
