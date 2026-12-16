package sharegrant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "share_grants"

var ResourceDefinition = metadata.BaseResource("ShareGrant", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"record_id":       metadata.UUIDField("RecordID", "record_id", false),
	"version_id":      metadata.UUIDField("VersionID", "version_id", false),
	"share_key_hash":  metadata.StringField("ShareKeyHash", "share_key_hash", ""),
	"recipient_hash":  metadata.NullableStringField("RecipientHash", "recipient_hash"),
	"permission_code": metadata.StringField("PermissionCode", "permission_code", ""),
	"purpose_code":    metadata.StringField("PurposeCode", "purpose_code", ""),
	"max_downloads":   metadata.NullableIntField("MaxDownloads", "max_downloads"),
	"download_count":  metadata.IntField("DownloadCount", "download_count", "0"),
	"expires_at":      metadata.TimeField("ExpiresAt", "expires_at"),
	"revoked_at":      metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"status":          metadata.StringField("Status", "status", ""),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
})
