package subscriptionagreementversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscription_agreement_versions"

var ResourceDefinition = metadata.BaseResource("SubscriptionAgreementVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"agreement_ref":   metadata.StringField("AgreementRef", "agreement_ref", ""),
	"currency_code":   metadata.StringField("CurrencyCode", "currency_code", ""),
	"effective_from":  metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_until": metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":             metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"pricing_snapshot":        metadata.JSONField("PricingSnapshot", "pricing_snapshot"),
	"status":                  metadata.EnumField("Status", "status", []string{"draft", "active", "retired", "submitted", "approved", "rejected", "published", "accepted"}),
	"version":                 metadata.IntField("Version", "version", ""),
	"draft_command_ref":       metadata.NullableStringField("DraftCommandRef", "draft_command_ref"),
	"draft_request_digest":    metadata.StringField("DraftRequestDigest", "draft_request_digest", ""),
	"terms_digest":            metadata.StringField("TermsDigest", "terms_digest", ""),
	"terms_snapshot":          metadata.JSONField("TermsSnapshot", "terms_snapshot"),
	"submission_actor_ref":    metadata.StringField("SubmissionActorRef", "submission_actor_ref", ""),
	"submission_command_ref":  metadata.NullableStringField("SubmissionCommandRef", "submission_command_ref"),
	"workflow_instance_ref":   metadata.StringField("WorkflowInstanceRef", "workflow_instance_ref", ""),
	"workflow_version_ref":    metadata.StringField("WorkflowVersionRef", "workflow_version_ref", ""),
	"approval_policy":         metadata.JSONField("ApprovalPolicy", "approval_policy"),
	"decision_digest":         metadata.StringField("DecisionDigest", "decision_digest", ""),
	"decision_event_ref":      metadata.StringField("DecisionEventRef", "decision_event_ref", ""),
	"decision_evidence":       metadata.JSONField("DecisionEvidence", "decision_evidence"),
	"acceptance_command_ref":  metadata.NullableStringField("AcceptanceCommandRef", "acceptance_command_ref"),
	"acceptance_ref":          metadata.StringField("AcceptanceRef", "acceptance_ref", ""),
	"accepted_at":             metadata.NullableTimeField("AcceptedAt", "accepted_at"),
	"accepted_by":             metadata.StringField("AcceptedBy", "accepted_by", ""),
	"activated_at":            metadata.NullableTimeField("ActivatedAt", "activated_at"),
	"activated_by":            metadata.StringField("ActivatedBy", "activated_by", ""),
	"activation_command_ref":  metadata.NullableStringField("ActivationCommandRef", "activation_command_ref"),
	"activation_ref":          metadata.StringField("ActivationRef", "activation_ref", ""),
	"publication_command_ref": metadata.NullableStringField("PublicationCommandRef", "publication_command_ref"),
	"published_at":            metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":            metadata.StringField("PublishedBy", "published_by", ""),
})
