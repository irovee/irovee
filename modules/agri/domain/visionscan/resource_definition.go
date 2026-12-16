package visionscan

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "vision_scans"

var ResourceDefinition = metadata.BaseResource("VisionScan", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"confidence":       metadata.FloatField("Confidence", "confidence", false),
	"crop_plan_id":     metadata.NullableStringField("CropPlanID", "crop_plan_id"),
	"farm_id":          metadata.NullableStringField("FarmID", "farm_id"),
	"field_id":         metadata.NullableStringField("FieldID", "field_id"),
	"image_mime_type":  metadata.StringField("ImageMimeType", "image_mime_type", ""),
	"image_reference":  metadata.StringField("ImageReference", "image_reference", ""),
	"image_size_bytes": metadata.IntField("ImageSizeBytes", "image_size_bytes", ""),
	"needs_review":     metadata.BoolField("NeedsReview", "needs_review", "false"),
	"primary_label":    metadata.NullableStringField("PrimaryLabel", "primary_label"),
	"provider_scan_id": metadata.NullableStringField("ProviderScanID", "provider_scan_id"),
	"recommendation":   metadata.TextField("Recommendation", "recommendation"),
	"review_decision":  metadata.NullableStringField("ReviewDecision", "review_decision"),
	"review_notes":     metadata.TextField("ReviewNotes", "review_notes"),
	"reviewed_at":      metadata.NullableTimeField("ReviewedAt", "reviewed_at"),
	"reviewed_by":      metadata.NullableStringField("ReviewedBy", "reviewed_by"),
	"severity":         metadata.EnumField("Severity", "severity", []string{"unknown", "low", "medium", "high", "critical"}),
	"status":           metadata.EnumField("Status", "status", []string{"processed", "needs_review", "confirmed", "rejected"}),
	"created_by":       metadata.TextField("CreatedBy", "created_by"),
	"updated_by":       metadata.TextField("UpdatedBy", "updated_by"),
})
