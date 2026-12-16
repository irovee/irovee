package publicationjobitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "publication_job_items"

var ResourceDefinition = metadata.BaseResource("PublicationJobItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"discrepancy":        metadata.JSONField("Discrepancy", "discrepancy"),
	"partition_key":      metadata.StringField("PartitionKey", "partition_key", ""),
	"publication_job_id": metadata.UUIDField("PublicationJobID", "publication_job_id", false),
	"source_count":       metadata.BigIntField("SourceCount", "source_count", false),
	"source_digest":      metadata.NullableStringField("SourceDigest", "source_digest"),
	"status":             metadata.EnumField("Status", "status", []string{"requested", "running", "succeeded", "failed", "cancelled"}),
	"target_count":       metadata.BigIntField("TargetCount", "target_count", false),
	"target_digest":      metadata.NullableStringField("TargetDigest", "target_digest"),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
