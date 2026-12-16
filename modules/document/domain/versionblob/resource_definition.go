package versionblob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "version_blobs"

var ResourceDefinition = metadata.BaseResource("VersionBlob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"version_id":       metadata.UUIDField("VersionID", "version_id", false),
	"blob_id":          metadata.UUIDField("BlobID", "blob_id", false),
	"role":             metadata.StringField("Role", "role", ""),
	"ordinal":          metadata.IntField("Ordinal", "ordinal", "0"),
	"binding_checksum": metadata.StringField("BindingChecksum", "binding_checksum", ""),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
})
