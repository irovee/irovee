package storagereconciliationitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storage_reconciliation_items"

var ResourceDefinition = metadata.BaseResource("StorageReconciliationItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"run_id":            metadata.UUIDField("RunID", "run_id", false),
	"blob_id":           metadata.UUIDField("BlobID", "blob_id", true),
	"object_key":        metadata.NullableStringField("ObjectKey", "object_key"),
	"finding_code":      metadata.StringField("FindingCode", "finding_code", ""),
	"expected_checksum": metadata.NullableStringField("ExpectedChecksum", "expected_checksum"),
	"actual_checksum":   metadata.NullableStringField("ActualChecksum", "actual_checksum"),
	"severity":          metadata.StringField("Severity", "severity", ""),
	"resolution_ref":    metadata.NullableStringField("ResolutionRef", "resolution_ref"),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
})
