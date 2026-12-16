package onboardingsourcereceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "onboarding_source_receipts"

var ResourceDefinition = metadata.BaseResource("OnboardingSourceReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"command_id":          metadata.UUIDField("CommandID", "command_id", false),
	"provisioning_run_id": metadata.UUIDField("ProvisioningRunID", "provisioning_run_id", false),
	"source_revision":     metadata.StringField("SourceRevision", "source_revision", ""),
	"input_digest":        metadata.StringField("InputDigest", "input_digest", ""),
	"result_digest":       metadata.StringField("ResultDigest", "result_digest", ""),
	"status":              metadata.EnumField("Status", "status", []string{"completed", "awaiting_review"}),
	"decision_code":       metadata.StringField("DecisionCode", "decision_code", ""),
	"purpose":             metadata.StringField("Purpose", "purpose", ""),
	"actor_ref":           metadata.StringField("ActorRef", "actor_ref", ""),
	"document_id":         metadata.UUIDField("DocumentID", "document_id", false),
	"version_id":          metadata.UUIDField("VersionID", "version_id", false),
	"blob_id":             metadata.UUIDField("BlobID", "blob_id", false),
	"quarantine_id":       metadata.UUIDField("QuarantineID", "quarantine_id", true),
	"receipt_json":        metadata.JSONField("ReceiptJson", "receipt_json"),
	"completed_at":        metadata.TimeField("CompletedAt", "completed_at"),
})
