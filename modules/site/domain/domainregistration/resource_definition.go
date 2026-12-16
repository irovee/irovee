package domainregistration

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "domain_registrations"

var ResourceDefinition = metadata.BaseResource("DomainRegistration", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"owner_kind":          metadata.EnumField("OwnerKind", "owner_kind", []string{"site_domain", "auth_tenant_domain"}),
	"owner_id":            metadata.StringField("OwnerID", "owner_id", ""),
	"hostname":            metadata.StringField("Hostname", "hostname", ""),
	"verification_status": metadata.EnumField("VerificationStatus", "verification_status", []string{"pending", "verified", "failed"}),
	"lifecycle_status":    metadata.EnumField("LifecycleStatus", "lifecycle_status", []string{"reserved", "released"}),
	"verified_at":         metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"released_at":         metadata.NullableTimeField("ReleasedAt", "released_at"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
