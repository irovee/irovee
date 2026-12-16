package productdocument

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_documents"

var ResourceDefinition = metadata.BaseResource("ProductDocument", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"document_id":      metadata.UUIDField("DocumentID", "document_id", false),
	"media_type":       metadata.StringField("MediaType", "media_type", ""),
	"retention_status": metadata.EnumField("RetentionStatus", "retention_status", []string{"active", "retained", "expired", "legal_hold", "purged"}),
	"sha256":           metadata.StringField("Sha256", "sha256", ""),
	"size_bytes":       metadata.BigIntField("SizeBytes", "size_bytes", false),
	"source_version":   metadata.StringField("SourceVersion", "source_version", ""),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
