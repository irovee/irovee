package egovresponseright

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_response_rights"

var ResourceDefinition = metadata.BaseResource("EgovResponseRight", TableName, map[string]metadata.FieldDefinition{
	"case_id":              metadata.UUIDField("CaseID", "case_id", false),
	"offer_version":        metadata.IntField("OfferVersion", "offer_version", ""),
	"subject_ref":          metadata.TextField("SubjectRef", "subject_ref"),
	"notice_intent_ref":    metadata.TextField("NoticeIntentRef", "notice_intent_ref"),
	"offered_at":           metadata.TimeField("OfferedAt", "offered_at"),
	"due_at":               metadata.TimeField("DueAt", "due_at"),
	"responded_at":         metadata.NullableTimeField("RespondedAt", "responded_at"),
	"waived_at":            metadata.NullableTimeField("WaivedAt", "waived_at"),
	"exception_code":       metadata.TextField("ExceptionCode", "exception_code"),
	"exception_review_ref": metadata.TextField("ExceptionReviewRef", "exception_review_ref"),
	"status":               metadata.EnumField("Status", "status", []string{"OFFERED", "RESPONDED", "WAIVED", "EXPIRED", "EXCEPTION_APPROVED"}),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":           metadata.TextField("CreatedBy", "created_by"),
	"updated_by":           metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":            metadata.LegacyTenantField(false),
})
