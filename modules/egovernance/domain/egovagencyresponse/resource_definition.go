package egovagencyresponse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_agency_responses"

var ResourceDefinition = metadata.BaseResource("EgovAgencyResponse", TableName, map[string]metadata.FieldDefinition{
	"notice_id":             metadata.UUIDField("NoticeID", "notice_id", false),
	"response_version":      metadata.IntField("ResponseVersion", "response_version", ""),
	"response_document_ref": metadata.TextField("ResponseDocumentRef", "response_document_ref"),
	"responder_actor_ref":   metadata.TextField("ResponderActorRef", "responder_actor_ref"),
	"response_summary":      metadata.TextField("ResponseSummary", "response_summary"),
	"submitted_at":          metadata.TimeField("SubmittedAt", "submitted_at"),
	"timeliness":            metadata.EnumField("Timeliness", "timeliness", []string{"ON_TIME", "LATE", "DISPUTED"}),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":            metadata.TextField("CreatedBy", "created_by"),
	"updated_by":            metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":             metadata.LegacyTenantField(false),
})
