package codekritiexamaccommodation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_accommodations"

var ResourceDefinition = metadata.BaseResource("CodekritiExamAccommodation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"approved_by":          metadata.NullableStringField("ApprovedBy", "approved_by"),
	"candidate_id":         metadata.StringField("CandidateID", "candidate_id", ""),
	"delivery_adjustments": metadata.JSONField("DeliveryAdjustments", "delivery_adjustments"),
	"extra_time_percent":   metadata.FloatField("ExtraTimePercent", "extra_time_percent", false),
	"rest_break_seconds":   metadata.IntField("RestBreakSeconds", "rest_break_seconds", "0"),
	"valid_until":          metadata.NullableTimeField("ValidUntil", "valid_until"),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
})
