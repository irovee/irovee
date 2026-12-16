package egovagencynotice

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_agency_notices"

var ResourceDefinition = metadata.BaseResource("EgovAgencyNotice", TableName, map[string]metadata.FieldDefinition{
	"case_id":             metadata.UUIDField("CaseID", "case_id", false),
	"agency_ref":          metadata.TextField("AgencyRef", "agency_ref"),
	"agency_snapshot":     metadata.JSONField("AgencySnapshot", "agency_snapshot"),
	"notice_document_ref": metadata.TextField("NoticeDocumentRef", "notice_document_ref"),
	"notice_version":      metadata.IntField("NoticeVersion", "notice_version", ""),
	"sla_policy_snapshot": metadata.JSONField("SlaPolicySnapshot", "sla_policy_snapshot"),
	"issued_at":           metadata.TimeField("IssuedAt", "issued_at"),
	"due_at":              metadata.TimeField("DueAt", "due_at"),
	"acknowledged_at":     metadata.NullableTimeField("AcknowledgedAt", "acknowledged_at"),
	"status":              metadata.EnumField("Status", "status", []string{"ISSUED", "DELIVERED", "ACKNOWLEDGED", "RESPONDED", "BREACHED", "CANCELLED"}),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":           metadata.LegacyTenantField(false),
})
