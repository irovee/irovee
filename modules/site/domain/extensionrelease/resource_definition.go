package extensionrelease

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extension_releases"

var ResourceDefinition = metadata.BaseResource("ExtensionRelease", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"approval_request_id": metadata.NullableStringField("ApprovalRequestID", "approval_request_id"),
	"listing_id":          metadata.StringField("ListingID", "listing_id", ""),
	"manifest":            metadata.JSONField("Manifest", "manifest"),
	"package_ref":         metadata.StringField("PackageRef", "package_ref", ""),
	"package_sha256":      metadata.StringField("PackageSha256", "package_sha256", ""),
	"published_at":        metadata.NullableTimeField("PublishedAt", "published_at"),
	"release_status":      metadata.EnumField("ReleaseStatus", "release_status", []string{"uploaded", "scanning", "review", "published", "rejected", "suspended", "deprecated", "withdrawn"}),
	"review_status":       metadata.EnumField("ReviewStatus", "review_status", []string{"draft", "review", "approved", "rejected", "suspended"}),
	"runtime_kind":        metadata.EnumField("RuntimeKind", "runtime_kind", []string{"declarative", "wasm", "external", "hybrid"}),
	"scan_status":         metadata.EnumField("ScanStatus", "scan_status", []string{"pending", "running", "passed", "failed"}),
	"security_report":     metadata.JSONField("SecurityReport", "security_report"),
	"version":             metadata.StringField("Version", "version", ""),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
