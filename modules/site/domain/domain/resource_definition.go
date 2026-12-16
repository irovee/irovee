package domain

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "domains"

// Domain is the migrated site_domains record: full legacy field parity
// (serving-relevant state included) so the move loses nothing. Columns
// the EE tier owns (tenant_id, partner_id) are added by overlay, never
// declared here — the OSS tree stays tenant-free by construction.
// Verification/TLS decay counters and error details travel with the
// row; re-verification happens post-cutover, not during the move.
var ResourceDefinition = metadata.BaseResource("Domain", TableName, map[string]metadata.FieldDefinition{
	"hostname":               metadata.StringField("Hostname", "hostname", ""),
	"site_id":                metadata.UUIDField("SiteID", "site_id", false),
	"environment_id":         metadata.UUIDField("EnvironmentID", "environment_id", false),
	"surface_key":            metadata.EnumField("SurfaceKey", "surface_key", []string{"api", "customer_web", "admin_web"}),
	"kind":                   metadata.EnumField("Kind", "kind", []string{"platform", "custom"}),
	"role":                   metadata.EnumField("Role", "role", []string{"primary", "alias"}),
	"verification_status":    metadata.EnumField("VerificationStatus", "verification_status", []string{"pending", "verified", "failed", "legacy_active"}),
	"verification_name":      metadata.NullableStringField("VerificationName", "verification_name"),
	"verification_value":     metadata.NullableStringField("VerificationValue", "verification_value"),
	"routing_record_type":    metadata.NullableStringField("RoutingRecordType", "routing_record_type"),
	"routing_record_name":    metadata.NullableStringField("RoutingRecordName", "routing_record_name"),
	"routing_record_value":   metadata.NullableStringField("RoutingRecordValue", "routing_record_value"),
	"routing_status":         metadata.EnumField("RoutingStatus", "routing_status", []string{"pending", "ready", "failed"}),
	"tls_status":             metadata.EnumField("TLSStatus", "tls_status", []string{"pending", "provisioning", "ready", "failed"}),
	"verified_at":            metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"certificate_expires_at": metadata.NullableTimeField("CertificateExpiresAt", "certificate_expires_at"),
	"last_checked_at":        metadata.NullableTimeField("LastCheckedAt", "last_checked_at"),
	"retry_count":            metadata.IntField("RetryCount", "retry_count", "0"),
	"next_retry_at":          metadata.NullableTimeField("NextRetryAt", "next_retry_at"),
	"error_code":             metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":          metadata.NullableStringField("ErrorMessage", "error_message"),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
