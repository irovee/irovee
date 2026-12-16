package customeraccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_accounts"

var ResourceDefinition = metadata.BaseResource("CustomerAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"organization_id":         metadata.TextField("OrganizationID", "organization_id"),
	"code":                    metadata.StringField("Code", "code", ""),
	"name":                    metadata.StringField("Name", "name", ""),
	"legal_name":              metadata.StringField("LegalName", "legal_name", ""),
	"account_type":            metadata.EnumField("AccountType", "account_type", []string{"prospect", "customer", "partner", "vendor", "other"}),
	"customer_classification": metadata.EnumField("CustomerClassification", "customer_classification", []string{"b2b", "b2c"}),
	"status":                  metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"owner_id":                metadata.UUIDField("OwnerID", "owner_id", true),
	"parent_account_id":       metadata.UUIDField("ParentAccountID", "parent_account_id", true),
	"website":                 metadata.NullableStringField("Website", "website"),
	"domain":                  metadata.NullableStringField("Domain", "domain"),
	"industry":                metadata.NullableStringField("Industry", "industry"),
	"employee_count":          metadata.NullableIntField("EmployeeCount", "employee_count"),
	"annual_revenue_minor":    metadata.BigIntField("AnnualRevenueMinor", "annual_revenue_minor", true),
	"currency_code":           metadata.StringField("CurrencyCode", "currency_code", ""),
	"billing_address":         metadata.JSONField("BillingAddress", "billing_address"),
	"shipping_address":        metadata.JSONField("ShippingAddress", "shipping_address"),
	"description":             metadata.TextField("Description", "description"),
	"revision":                metadata.BigIntField("Revision", "revision", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
