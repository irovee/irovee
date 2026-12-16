package retentionrunitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_run_items"

var ResourceDefinition = metadata.BaseResource("RetentionRunItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"retention_run_id": metadata.UUIDField("RetentionRunID", "retention_run_id", false),
	"batch_number":     metadata.IntField("BatchNumber", "batch_number", ""),
	"cursor_before":    metadata.TextField("CursorBefore", "cursor_before"),
	"cursor_after":     metadata.TextField("CursorAfter", "cursor_after"),
	"scanned_count":    metadata.BigIntField("ScannedCount", "scanned_count", false),
	"held_count":       metadata.BigIntField("HeldCount", "held_count", false),
	"disposed_count":   metadata.BigIntField("DisposedCount", "disposed_count", false),
	"result_digest":    metadata.TextField("ResultDigest", "result_digest"),
	"completed_at":     metadata.TimeField("CompletedAt", "completed_at"),
})
