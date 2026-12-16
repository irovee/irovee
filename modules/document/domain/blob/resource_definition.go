package blob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "blobs"

var ResourceDefinition = metadata.BaseResource("Blob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"provider_key":               metadata.StringField("ProviderKey", "provider_key", ""),
	"object_key":                 metadata.StringField("ObjectKey", "object_key", ""),
	"checksum_algorithm":         metadata.StringField("ChecksumAlgorithm", "checksum_algorithm", ""),
	"checksum_value":             metadata.StringField("ChecksumValue", "checksum_value", ""),
	"size_bytes":                 metadata.BigIntField("SizeBytes", "size_bytes", false),
	"media_type":                 metadata.StringField("MediaType", "media_type", ""),
	"encryption_key_ref":         metadata.StringField("EncryptionKeyRef", "encryption_key_ref", ""),
	"encryption_key_version_ref": metadata.NullableStringField("EncryptionKeyVersionRef", "encryption_key_version_ref"),
	"region":                     metadata.StringField("Region", "region", ""),
	"storage_class":              metadata.StringField("StorageClass", "storage_class", ""),
	"custody_status":             metadata.StringField("CustodyStatus", "custody_status", ""),
	"status":                     metadata.StringField("Status", "status", ""),
	"row_version":                metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
})
