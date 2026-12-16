package customeraccountcontact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_account_contacts"

var ResourceDefinition = metadata.BaseResource("CustomerAccountContact", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"account_id": metadata.UUIDField("AccountID", "account_id", false),
	"contact_id": metadata.UUIDField("ContactID", "contact_id", false),
	"role":       metadata.NullableStringField("Role", "role"),
	"is_primary": metadata.BoolField("IsPrimary", "is_primary", "false"),
	"started_at": metadata.NullableTimeField("StartedAt", "started_at"),
	"ended_at":   metadata.NullableTimeField("EndedAt", "ended_at"),
	"status":     metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
