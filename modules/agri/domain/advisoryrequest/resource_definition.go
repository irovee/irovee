package advisoryrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "advisory_requests"

var ResourceDefinition = metadata.BaseResource("AdvisoryRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"answer":              metadata.TextField("Answer", "answer"),
	"confidence":          metadata.FloatField("Confidence", "confidence", false),
	"crop_plan_id":        metadata.NullableStringField("CropPlanID", "crop_plan_id"),
	"disclaimer":          metadata.TextField("Disclaimer", "disclaimer"),
	"farm_id":             metadata.NullableStringField("FarmID", "farm_id"),
	"field_id":            metadata.NullableStringField("FieldID", "field_id"),
	"needs_review":        metadata.BoolField("NeedsReview", "needs_review", "false"),
	"provider_request_id": metadata.NullableStringField("ProviderRequestID", "provider_request_id"),
	"question":            metadata.TextField("Question", "question"),
	"recommendation":      metadata.TextField("Recommendation", "recommendation"),
	"review_decision":     metadata.NullableStringField("ReviewDecision", "review_decision"),
	"review_notes":        metadata.TextField("ReviewNotes", "review_notes"),
	"reviewed_at":         metadata.NullableTimeField("ReviewedAt", "reviewed_at"),
	"reviewed_by":         metadata.NullableStringField("ReviewedBy", "reviewed_by"),
	"source_count":        metadata.IntField("SourceCount", "source_count", "0"),
	"status":              metadata.EnumField("Status", "status", []string{"answered", "needs_review", "approved", "rejected"}),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
})
