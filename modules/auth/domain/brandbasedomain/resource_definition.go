package brandbasedomain

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "brand_base_domains"

var ResourceDefinition = metadata.BaseResource("BrandBaseDomain", TableName, map[string]metadata.FieldDefinition{
	"scope_type":              metadata.TextField("ScopeType", "scope_type"),
	"scope_ref":               metadata.TextField("ScopeRef", "scope_ref"),
	"base_domain":             metadata.TextField("BaseDomain", "base_domain"),
	"status":                  metadata.TextField("Status", "status"),
	"verification_token_hash": metadata.TextField("VerificationTokenHash", "verification_token_hash"),
	"wildcard_ready":          metadata.BoolField("WildcardReady", "wildcard_ready", "false"),
	"verified_at":             metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"created_by":              metadata.TextField("CreatedBy", "created_by"),
	"updated_by":              metadata.TextField("UpdatedBy", "updated_by"),
	"dns_failure_count":       metadata.IntField("DnsFailureCount", "dns_failure_count", "0"),
	"last_dns_checked_at":     metadata.NullableTimeField("LastDnsCheckedAt", "last_dns_checked_at"),
})
