package tenantdomain

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_domains"

var ResourceDefinition = metadata.BaseResource("TenantDomain", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"domain_type": metadata.StringField("DomainType", "domain_type", ""),
	"host":        metadata.StringField("Host", "host", ""),
	"is_primary":  metadata.BoolField("IsPrimary", "is_primary", "false"),
	"site_key":    metadata.StringField("SiteKey", "site_key", ""),
	"status":      metadata.StringField("Status", "status", ""),
	"verified_at": metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"created_by":  metadata.TextField("CreatedBy", "created_by"),
	"updated_by":  metadata.TextField("UpdatedBy", "updated_by"),
	// legacy: carried-over tenant_ref_id (descriptor/reference, not a scope discriminator).
	"tenant_ref_id":           metadata.LegacyCarried(metadata.UUIDField("TenantRefID", "tenant_ref_id", false)),
	"cname_target":            metadata.NullableStringField("CnameTarget", "cname_target"),
	"last_verification_at":    metadata.NullableTimeField("LastVerificationAt", "last_verification_at"),
	"last_verification_error": metadata.TextField("LastVerificationError", "last_verification_error"),
})
