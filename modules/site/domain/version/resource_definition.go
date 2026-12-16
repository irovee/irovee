package version

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "versions"

var ResourceDefinition = metadata.BaseResource("Version", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"content_hash":      metadata.StringField("ContentHash", "content_hash", ""),
	"label":             metadata.NullableStringField("Label", "label"),
	"notes":             metadata.TextField("Notes", "notes"),
	"published_at":      metadata.TimeField("PublishedAt", "published_at"),
	"site_id":           metadata.StringField("SiteID", "site_id", ""),
	"snapshot":          metadata.JSONField("Snapshot", "snapshot"),
	"source_version_id": metadata.NullableStringField("SourceVersionID", "source_version_id"),
	"version_number":    metadata.IntField("VersionNumber", "version_number", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"checksum":          metadata.StringField("Checksum", "checksum", ""),
	"status":            metadata.EnumField("Status", "status", []string{"published", "recovery", "archived"}),
	"snapshot_kind":     metadata.EnumField("SnapshotKind", "snapshot_kind", []string{"published", "recovery"}),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
})
