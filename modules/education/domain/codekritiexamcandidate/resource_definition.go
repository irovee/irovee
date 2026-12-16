package codekritiexamcandidate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_candidates"

var ResourceDefinition = metadata.BaseResource("CodekritiExamCandidate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"access_mode":        metadata.EnumField("AccessMode", "access_mode", []string{"auth_user", "invite", "access_code", "external_identity", "lti", "test_center"}),
	"assignment_id":      metadata.StringField("AssignmentID", "assignment_id", ""),
	"external_reference": metadata.NullableStringField("ExternalReference", "external_reference"),
	"identity_policy":    metadata.JSONField("IdentityPolicy", "identity_policy"),
	"metadata_json":      metadata.JSONField("MetadataJson", "metadata_json"),
	"status":             metadata.EnumField("Status", "status", []string{"invited", "eligible", "checked_in", "started", "submitted", "disqualified", "absent", "completed"}),
	"subject_id":         metadata.StringField("SubjectID", "subject_id", ""),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
