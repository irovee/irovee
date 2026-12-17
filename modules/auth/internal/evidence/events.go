package evidence

import (
	"time"
)

// Option configures evidence writers and hook adapters.
type Option func(*config)

type config struct {
	outboxSchema string
	extraEvents  map[string]struct{}
	now          func() time.Time
}

func newConfig(opts []Option) config {
	cfg := config{
		outboxSchema: DefaultOutboxSchema,
		extraEvents:  map[string]struct{}{},
		now:          func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// WithOutboxSchema selects the outbox schema/table. Empty defaults to the
// canonical base schema.
func WithOutboxSchema(schema string) Option {
	return func(c *config) {
		if schema != "" {
			c.outboxSchema = schema
		}
	}
}

// WithAdditionalEventTypes extends the strict allowlist for an emitter that
// owns additional versioned event types. Defaults stay closed.
func WithAdditionalEventTypes(types ...string) Option {
	return func(c *config) {
		if c.extraEvents == nil {
			c.extraEvents = map[string]struct{}{}
		}
		for _, eventType := range types {
			if trimmed := trimSpace(eventType); trimmed != "" {
				c.extraEvents[trimmed] = struct{}{}
			}
		}
	}
}

// WithClock injects a deterministic clock for zero OccurredAt values.
func WithClock(now func() time.Time) Option {
	return func(c *config) {
		if now != nil {
			c.now = func() time.Time { return now().UTC() }
		}
	}
}

func (c config) allowedEventTypes() map[string]struct{} {
	out := make(map[string]struct{}, len(defaultAllowedEventTypes)+len(c.extraEvents))
	for _, t := range defaultAllowedEventTypes {
		out[t] = struct{}{}
	}
	for t := range c.extraEvents {
		out[t] = struct{}{}
	}
	return out
}

// Policy/security evidence types emitted by governed EE policy mutations.
var policyEvidenceEventTypes = []string{
	"authorization.policy.applied",
	"authorization.policy.tightened",
	"authorization.wildcard_grants.tightened",
	"authorization.role_grants.replaced",
	"authorization.assignment.created",
	"authorization.transaction.created",
	"authorization.transaction.consumed",
	"authorization.permission_catalog.ensured",
	"authorization.platform_manifest.reconciled",
	"authorization.platform_manifest.permissions_deprecated",
	"authorization.signup.managed_roles_ensured",
	"authorization.signup.managed_grants_reconciled",
	"authorization.signup.template_roles_attached",
}

// OSS ceremony audit hook actions. These are the exact actions emitted by
// the ported partner/platform-admin/tenant-member/invite/onboarding flows
// plus the versioned domain actions documented for support delegation,
// module entitlements/purge-lite, and tenant deletion hooks.
var hookAuditEventTypes = []string{
	// Partner lifecycle / onboarding.
	"auth.partner_onboarding.draft_created",
	"auth.partner_onboarding.draft_updated",
	"auth.partner_onboarding.submitted",
	"auth.partner_onboarding.retry_requested",
	"auth.partner_onboarding.cancelled",
	"auth.partner_onboarding.readiness_recorded",
	"auth.partner.activated",
	"auth.partner_onboarding.control_plane_provisioned",
	"auth.partner_onboarding.provisioning_failed",
	// Partner admin invites.
	"auth.partner_admin.invite.created",
	"auth.partner_admin.invite.accepted",
	"auth.partner_admin.invite.revoked",
	"auth.partner_admin.membership.revoked",
	// Platform administration.
	"auth.platform_admin.invite.created",
	"auth.platform_admin.invite.accepted",
	"auth.platform_admin.invite.revoked",
	"auth.platform_admin.membership.revoked",
	// Tenant members.
	"auth.tenant_member.added",
	"auth.tenant_member.role_changed",
	"auth.tenant_member.suspended",
	"auth.tenant_member.removed",
	// Tenant invites.
	"auth.tenant_invite.created",
	"auth.tenant_invite.accepted",
	"auth.tenant_invite.revoked",
	// Tenant onboarding basics.
	"auth.tenant_onboarding.organization.updated",
	"auth.tenant_onboarding.legal_entity.updated",
	"auth.tenant_onboarding.regional_settings.updated",
	// Support delegation.
	"auth.support_delegation.grant.approved",
	"auth.support_delegation.grant.created",
	"auth.support_delegation.grant.revoked",
	"auth.support_delegation.session.linked",
	// Module entitlement lifecycle.
	"auth.module_entitlement.app.set",
	"auth.module_entitlement.tenant.changed",
	"auth.module_entitlement.deletion_policy.updated",
	// Module purge-lite / dispatch.
	"auth.module_purge.job.created",
	"auth.module_purge.job.cancelled",
	"auth.module_purge.job.retried",
	"auth.module_purge.event.recorded",
	"auth.module_purge.terminal.recorded",
	"auth.module_data.purge_requested",
	// Tenant deletion.
	"auth.tenant_deletion.requested",
	"auth.tenant_deletion.restored",
	"auth.tenant_deletion.cancelled",
	"auth.tenant_deletion.retried",
	"auth.tenant_deletion.executed",
	"auth.tenant_deletion.failed",
}

// Provisioning mutation-audit actions (EE provisioning evidence sink).
var provisioningAuditEventTypes = []string{
	"auth.tenant.provisioning_started.v1",
	"auth.tenant.activated",
	"auth.tenant.provisioning_failed",
	"auth.saga.completed",
	"auth.saga.failed",
	"auth.saga.waiting_external",
}

var defaultAllowedEventTypes = append(
	append(append([]string{}, policyEvidenceEventTypes...), hookAuditEventTypes...),
	provisioningAuditEventTypes...,
)

// allowedMetadataKeys is the closed safe-key vocabulary shared by the
// evidence adapters. Sensitive keys (tokens, secrets, credentials, hashes,
// raw email, authorization material, etc.) are intentionally absent and are
// also rejected by the key-shape guard in isSensitiveKey.
var allowedMetadataKeys = map[string]struct{}{
	// Policy evidence keys (kept in lockstep with EE policy/evidence.go).
	"account_id":                  {},
	"actor_id":                    {},
	"admin_grant_count":           {},
	"affected_app_count":          {},
	"app_id":                      {},
	"assignment_count":            {},
	"assignment_id":               {},
	"attached":                    {},
	"authorization_version":       {},
	"changed":                     {},
	"client_id":                   {},
	"custom_permission_count":     {},
	"deferred_app_count":          {},
	"deprecated_permission_count": {},
	"deprecated_transition_count": {},
	"grant_count":                 {},
	"module_key":                  {},
	"manifest_version":            {},
	"owner_account_id":            {},
	"owner_grant_count":           {},
	"permission_catalog_version":  {},
	"permission_claim_format":     {},
	"permission_count":            {},
	"permission_enforcement_mode": {},
	"permission_grant_mode":       {},
	"principal_id":                {},
	"principal_type":              {},
	"pruned_api_key_grants":       {},
	"pruned_role_grants":          {},
	"reason":                      {},
	"reauthentication_required":   {},
	"resource_id":                 {},
	"revoked_refresh_tokens":      {},
	"revoked_sessions":            {},
	"role_count":                  {},
	"role_id":                     {},
	"role_name":                   {},
	"scope_type":                  {},
	"source":                      {},
	"source_revision":             {},
	"transaction_id":              {},
	"version":                     {},
	"wildcard_grant_count":        {},
	// Hook/audit projection keys.
	"event_id":                  {},
	"event_type":                {},
	"target_type":               {},
	"target_id":                 {},
	"outcome":                   {},
	"partner_id":                {},
	"onboarding_id":             {},
	"request_digest":            {},
	"from":                      {},
	"to":                        {},
	"gate":                      {},
	"ready":                     {},
	"issuer":                    {},
	"workflow_instance_id":      {},
	"application_id":            {},
	"site_id":                   {},
	"oauth_client_id":           {},
	"control_plane_status":      {},
	"failure_code":              {},
	"failure_message":           {},
	"role":                      {},
	"email_domain":              {},
	"invite_id":                 {},
	"code":                      {},
	"name":                      {},
	"status":                    {},
	"country_code":              {},
	"base_currency":             {},
	"default_locale":            {},
	"time_zone":                 {},
	"realm_account_created":     {},
	"realm_account_id":          {},
	"activated_application_ids": {},
	// Support delegation / module entitlement / purge / deletion keys.
	"grant_id":            {},
	"session_id":          {},
	"enabled":             {},
	"retention_days":      {},
	"job_id":              {},
	"attempt_id":          {},
	"generation":          {},
	"due_at":              {},
	"deleted_rows":        {},
	"anonymized_rows":     {},
	"retained_rows":       {},
	"failed_step":         {},
	"error_code":          {},
	"attempt_count":       {},
	"manifest_hash":       {},
	"result_digest":       {},
	"source_module":       {},
	"correlation_id":      {},
	"business_key":        {},
	"provisioning_run_id": {},
	"request_id":          {},
	"causation_id":        {},
	"purpose":             {},
	"actor_type":          {},
	"attributes":          {},
}

func isAllowedEventType(eventType string, allowed map[string]struct{}) bool {
	_, ok := allowed[eventType]
	return ok
}

func isAllowedMetadataKey(key string) bool {
	_, ok := allowedMetadataKeys[key]
	return ok
}
