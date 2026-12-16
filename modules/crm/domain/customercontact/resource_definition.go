package customercontact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_contacts"

var ResourceDefinition = metadata.BaseResource("CustomerContact", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"organization_id":    metadata.TextField("OrganizationID", "organization_id"),
	"code":               metadata.StringField("Code", "code", ""),
	"first_name":         metadata.StringField("FirstName", "first_name", ""),
	"last_name":          metadata.NullableStringField("LastName", "last_name"),
	"display_name":       metadata.StringField("DisplayName", "display_name", ""),
	"email":              metadata.NullableStringField("Email", "email"),
	"phone":              metadata.NullableStringField("Phone", "phone"),
	"email_hash":         metadata.NullableStringField("EmailHash", "email_hash"),
	"phone_hash":         metadata.NullableStringField("PhoneHash", "phone_hash"),
	"job_title":          metadata.NullableStringField("JobTitle", "job_title"),
	"department":         metadata.NullableStringField("Department", "department"),
	"owner_id":           metadata.UUIDField("OwnerID", "owner_id", true),
	"status":             metadata.EnumField("Status", "status", []string{"active", "inactive", "anonymized", "archived"}),
	"preferred_language": metadata.NullableStringField("PreferredLanguage", "preferred_language"),
	"timezone":           metadata.NullableStringField("Timezone", "timezone"),
	"do_not_contact":     metadata.BoolField("DoNotContact", "do_not_contact", "false"),
	"address":            metadata.JSONField("Address", "address"),
	"description":        metadata.TextField("Description", "description"),
	"revision":           metadata.BigIntField("Revision", "revision", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
