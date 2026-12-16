package publicationmanifest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "publication_manifests"

var ResourceDefinition = metadata.BaseResource("PublicationManifest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                         metadata.LegacyTenantField(false),
	"artifact_document_id":              metadata.UUIDField("ArtifactDocumentID", "artifact_document_id", true),
	"artifact_encryption_key_reference": metadata.NullableStringField("ArtifactEncryptionKeyReference", "artifact_encryption_key_reference"),
	"artifact_media_type":               metadata.NullableStringField("ArtifactMediaType", "artifact_media_type"),
	"artifact_object_reference":         metadata.NullableStringField("ArtifactObjectReference", "artifact_object_reference"),
	"artifact_retention_status":         metadata.NullableStringField("ArtifactRetentionStatus", "artifact_retention_status"),
	"artifact_sha256":                   metadata.NullableStringField("ArtifactSha256", "artifact_sha256"),
	"artifact_signing_key_reference":    metadata.NullableStringField("ArtifactSigningKeyReference", "artifact_signing_key_reference"),
	"artifact_size_bytes":               metadata.BigIntField("ArtifactSizeBytes", "artifact_size_bytes", true),
	"artifact_source_version":           metadata.NullableStringField("ArtifactSourceVersion", "artifact_source_version"),
	"catalog_version_id":                metadata.UUIDField("CatalogVersionID", "catalog_version_id", false),
	"certified_at":                      metadata.TimeField("CertifiedAt", "certified_at"),
	"channel_projection_id":             metadata.UUIDField("ChannelProjectionID", "channel_projection_id", false),
	"content_hash":                      metadata.StringField("ContentHash", "content_hash", ""),
	"item_count":                        metadata.BigIntField("ItemCount", "item_count", false),
	"legal_hold_reference":              metadata.NullableStringField("LegalHoldReference", "legal_hold_reference"),
	"publication_job_id":                metadata.UUIDField("PublicationJobID", "publication_job_id", false),
	"retention_reference":               metadata.StringField("RetentionReference", "retention_reference", ""),
	"source_event_id":                   metadata.UUIDField("SourceEventID", "source_event_id", false),
	"supersedes_record_id":              metadata.UUIDField("SupersedesRecordID", "supersedes_record_id", true),
	"created_by":                        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                        metadata.UUIDField("UpdatedBy", "updated_by", false),
})
