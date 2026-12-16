package lead

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "leads"

var ResourceDefinition = metadata.BaseResource("Lead", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"code":                     metadata.StringField("Code", "code", ""),
	"company_name":             metadata.NullableStringField("CompanyName", "company_name"),
	"converted_account_id":     metadata.NullableStringField("ConvertedAccountID", "converted_account_id"),
	"converted_at":             metadata.NullableTimeField("ConvertedAt", "converted_at"),
	"converted_contact_id":     metadata.NullableStringField("ConvertedContactID", "converted_contact_id"),
	"converted_opportunity_id": metadata.NullableStringField("ConvertedOpportunityID", "converted_opportunity_id"),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"description":              metadata.TextField("Description", "description"),
	"email":                    metadata.NullableStringField("Email", "email"),
	"email_hash":               metadata.NullableStringField("EmailHash", "email_hash"),
	"estimated_value_minor":    metadata.BigIntField("EstimatedValueMinor", "estimated_value_minor", true),
	"expected_close_date":      metadata.NullableTimeField("ExpectedCloseDate", "expected_close_date"),
	"first_name":               metadata.StringField("FirstName", "first_name", ""),
	"last_name":                metadata.NullableStringField("LastName", "last_name"),
	"owner_id":                 metadata.UUIDField("OwnerID", "owner_id", true),
	"phone":                    metadata.NullableStringField("Phone", "phone"),
	"phone_hash":               metadata.NullableStringField("PhoneHash", "phone_hash"),
	"rating":                   metadata.EnumField("Rating", "rating", []string{"cold", "warm", "hot"}),
	"revision":                 metadata.BigIntField("Revision", "revision", false),
	"score":                    metadata.IntField("Score", "score", "0"),
	"source":                   metadata.StringField("Source", "source", ""),
	"status":                   metadata.EnumField("Status", "status", []string{"new", "working", "qualified", "unqualified", "converted", "archived"}),
	"unqualified_reason":       metadata.NullableStringField("UnqualifiedReason", "unqualified_reason"),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"legal_entity_id":          metadata.TextField("LegalEntityID", "legal_entity_id"),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":          metadata.UUIDField("OrganizationID", "organization_id", false),
})
