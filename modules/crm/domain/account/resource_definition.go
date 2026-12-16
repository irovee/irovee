package account

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "accounts"

var ResourceDefinition = metadata.BaseResource("Account", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"account_type":         metadata.EnumField("AccountType", "account_type", []string{"prospect", "customer", "partner", "vendor", "other"}),
	"annual_revenue_minor": metadata.BigIntField("AnnualRevenueMinor", "annual_revenue_minor", true),
	"billing_address":      metadata.JSONField("BillingAddress", "billing_address"),
	"code":                 metadata.StringField("Code", "code", ""),
	"currency_code":        metadata.StringField("CurrencyCode", "currency_code", ""),
	"description":          metadata.TextField("Description", "description"),
	"domain":               metadata.NullableStringField("Domain", "domain"),
	"employee_count":       metadata.NullableIntField("EmployeeCount", "employee_count"),
	"industry":             metadata.NullableStringField("Industry", "industry"),
	"name":                 metadata.StringField("Name", "name", ""),
	"owner_id":             metadata.UUIDField("OwnerID", "owner_id", true),
	"parent_account_id":    metadata.NullableStringField("ParentAccountID", "parent_account_id"),
	"revision":             metadata.BigIntField("Revision", "revision", false),
	"shipping_address":     metadata.JSONField("ShippingAddress", "shipping_address"),
	"status":               metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"website":              metadata.NullableStringField("Website", "website"),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"organization_id":      metadata.TextField("OrganizationID", "organization_id"),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
	"party_entity_id":      metadata.UUIDField("PartyEntityID", "party_entity_id", true),
})
