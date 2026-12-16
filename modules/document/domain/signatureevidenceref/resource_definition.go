package signatureevidenceref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "signature_evidence_refs"

var ResourceDefinition = metadata.BaseResource("SignatureEvidenceRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"version_id":               metadata.UUIDField("VersionID", "version_id", false),
	"provider_transaction_ref": metadata.StringField("ProviderTransactionRef", "provider_transaction_ref", ""),
	"signer_subject_refs":      metadata.JSONField("SignerSubjectRefs", "signer_subject_refs"),
	"signed_version_id":        metadata.UUIDField("SignedVersionID", "signed_version_id", false),
	"verification_checksum":    metadata.StringField("VerificationChecksum", "verification_checksum", ""),
	"verified_at":              metadata.TimeField("VerifiedAt", "verified_at"),
	"workflow_instance_ref":    metadata.NullableStringField("WorkflowInstanceRef", "workflow_instance_ref"),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
})
