package instrumentversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "instrument_versions"

var ResourceDefinition = metadata.BaseResource("InstrumentVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"available_at":        metadata.TimeField("AvailableAt", "available_at"),
	"content_hash":        metadata.TextField("ContentHash", "content_hash"),
	"contract":            metadata.JSONField("Contract", "contract"),
	"dataset_snapshot_id": metadata.UUIDField("DatasetSnapshotID", "dataset_snapshot_id", false),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"instrument_id":       metadata.UUIDField("InstrumentID", "instrument_id", false),
	"source_ref":          metadata.TextField("SourceRef", "source_ref"),
	"version":             metadata.IntField("Version", "version", ""),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
