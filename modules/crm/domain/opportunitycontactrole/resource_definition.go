package opportunitycontactrole

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "opportunity_contact_roles"

var ResourceDefinition = metadata.BaseResource("OpportunityContactRole", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"contact_id":      metadata.StringField("ContactID", "contact_id", ""),
	"influence":       metadata.EnumField("Influence", "influence", []string{"champion", "positive", "neutral", "negative", "blocker"}),
	"is_primary":      metadata.BoolField("IsPrimary", "is_primary", "false"),
	"opportunity_id":  metadata.StringField("OpportunityID", "opportunity_id", ""),
	"role":            metadata.StringField("Role", "role", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
