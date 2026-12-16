package accountcontact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "account_contacts"

var ResourceDefinition = metadata.BaseResource("AccountContact", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"account_id":      metadata.StringField("AccountID", "account_id", ""),
	"contact_id":      metadata.StringField("ContactID", "contact_id", ""),
	"ended_at":        metadata.NullableTimeField("EndedAt", "ended_at"),
	"is_primary":      metadata.BoolField("IsPrimary", "is_primary", "false"),
	"role":            metadata.NullableStringField("Role", "role"),
	"started_at":      metadata.NullableTimeField("StartedAt", "started_at"),
	"status":          metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
