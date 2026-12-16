package connectiondomain

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "connection_domains"

var ResourceDefinition = metadata.BaseResource("ConnectionDomain", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"connection_id":           metadata.UUIDField("ConnectionID", "connection_id", false),
	"domain":                  metadata.StringField("Domain", "domain", ""),
	"verification_status":     metadata.StringField("VerificationStatus", "verification_status", ""),
	"verification_token_hash": metadata.NullableStringField("VerificationTokenHash", "verification_token_hash"),
	"verified_at":             metadata.NullableTimeField("VerifiedAt", "verified_at"),
})
