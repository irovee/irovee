package egovredactionderivative

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_redaction_derivatives"

var ResourceDefinition = metadata.BaseResource("EgovRedactionDerivative", TableName, map[string]metadata.FieldDefinition{
	"case_id":                 metadata.UUIDField("CaseID", "case_id", false),
	"source_manifest_id":      metadata.UUIDField("SourceManifestID", "source_manifest_id", false),
	"derivative_document_ref": metadata.TextField("DerivativeDocumentRef", "derivative_document_ref"),
	"derivative_sha256":       metadata.StringField("DerivativeSha256", "derivative_sha256", ""),
	"operation_manifest":      metadata.JSONField("OperationManifest", "operation_manifest"),
	"redaction_reason_codes":  metadata.JSONField("RedactionReasonCodes", "redaction_reason_codes"),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":              metadata.TextField("CreatedBy", "created_by"),
	"updated_by":              metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":               metadata.LegacyTenantField(false),
})
