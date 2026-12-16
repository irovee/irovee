package mobilestorereleaseref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mobile_store_release_refs"

var ResourceDefinition = metadata.BaseResource("MobileStoreReleaseRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"approved_at":       metadata.NullableTimeField("ApprovedAt", "approved_at"),
	"evidence_ref":      metadata.NullableStringField("EvidenceRef", "evidence_ref"),
	"mobile_build_id":   metadata.UUIDField("MobileBuildID", "mobile_build_id", false),
	"platform":          metadata.StringField("Platform", "platform", ""),
	"released_at":       metadata.NullableTimeField("ReleasedAt", "released_at"),
	"store_app_ref":     metadata.StringField("StoreAppRef", "store_app_ref", ""),
	"store_release_ref": metadata.NullableStringField("StoreReleaseRef", "store_release_ref"),
	"submission_status": metadata.EnumField("SubmissionStatus", "submission_status", []string{"draft", "submitted", "approved", "rejected", "released"}),
	"submitted_at":      metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"track":             metadata.StringField("Track", "track", ""),
	"version_code":      metadata.StringField("VersionCode", "version_code", ""),
	"version_name":      metadata.StringField("VersionName", "version_name", ""),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
