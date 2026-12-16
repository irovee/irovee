package certificationtype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "certification_types"

var ResourceDefinition = metadata.BaseResource("CertificationType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"code":                  metadata.StringField("Code", "code", ""),
	"issuing_organization":  metadata.NullableStringField("IssuingOrganization", "issuing_organization"),
	"name":                  metadata.StringField("Name", "name", ""),
	"renewal_period_months": metadata.NullableIntField("RenewalPeriodMonths", "renewal_period_months"),
	"requires_expiry":       metadata.BoolField("RequiresExpiry", "requires_expiry", "false"),
	"status":                metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "DRAFT"}),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
