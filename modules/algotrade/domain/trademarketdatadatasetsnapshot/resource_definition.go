package trademarketdatadatasetsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_market_data_dataset_snapshots"

var ResourceDefinition = metadata.BaseResource("TradeMarketDataDatasetSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"calendar_version_ref":  metadata.TextField("CalendarVersionRef", "calendar_version_ref"),
	"checksum":              metadata.TextField("Checksum", "checksum"),
	"dataset_key":           metadata.TextField("DatasetKey", "dataset_key"),
	"manifest_document_ref": metadata.TextField("ManifestDocumentRef", "manifest_document_ref"),
	"range_from":            metadata.TimeField("RangeFrom", "range_from"),
	"range_to":              metadata.TimeField("RangeTo", "range_to"),
	"revision":              metadata.IntField("Revision", "revision", ""),
	"sealed_at":             metadata.TimeField("SealedAt", "sealed_at"),
	"source_versions":       metadata.JSONField("SourceVersions", "source_versions"),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"assurance_level":       metadata.EnumField("AssuranceLevel", "assurance_level", []string{"research", "certified"}),
})
