package registration

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "registrations"

var ResourceDefinition = metadata.BaseResource("Registration", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"jurisdiction_ref":    metadata.StringField("JurisdictionRef", "jurisdiction_ref", ""),
	"registration_number": metadata.StringField("RegistrationNumber", "registration_number", ""),
	"scheme":              metadata.StringField("Scheme", "scheme", ""),
	"status":              metadata.EnumField("Status", "status", []string{"active", "suspended", "closed"}),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
