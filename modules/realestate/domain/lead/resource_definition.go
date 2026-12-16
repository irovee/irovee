package lead

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "leads"

var ResourceDefinition = metadata.BaseResource("Lead", TableName, map[string]metadata.FieldDefinition{
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":     metadata.LegacyTenantField(false),
	"website_id":    metadata.NullableStringField("WebsiteID", "website_id"),
	"project_id":    metadata.NullableStringField("ProjectID", "project_id"),
	"listing_id":    metadata.NullableStringField("ListingID", "listing_id"),
	"name":          metadata.StringField("Name", "name", ""),
	"email":         metadata.NullableStringField("Email", "email"),
	"phone":         metadata.StringField("Phone", "phone", ""),
	"source":        metadata.StringField("Source", "source", ""),
	"intent":        metadata.NullableStringField("Intent", "intent"),
	"budget_cents":  metadata.BigIntField("BudgetCents", "budget_cents", false),
	"currency_code": metadata.StringField("CurrencyCode", "currency_code", ""),
	"status":        metadata.StringField("Status", "status", ""),
	"notes":         metadata.TextField("Notes", "notes"),
})
