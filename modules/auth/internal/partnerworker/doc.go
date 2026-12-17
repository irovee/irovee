// Package partnerworker is the background partner onboarding/readiness worker
// for the pilot Auth service.
//
// The worker polls auth.partner_onboarding_runs for approved runs that still
// have automated participant work, claims each run with a fenced lease stored
// in readiness_json["partner_worker"], and drives the existing
// ceremony.PartnerOnboardingService and participant ports:
//
//   - control-plane provisioning through
//     ceremony.PartnerControlPlaneProvisioner (via
//     PartnerOnboardingService.ProvisionControlPlane), followed by the
//     auth_control_plane readiness gate
//   - Billing sales-authorization activation through
//     ceremony.PartnerBillingParticipant, followed by the
//     billing_authorizations readiness gate
//   - first-administrator acceptance polling from the governed
//     partner_admin_invites rows, followed by the admin_accepted gate
//   - Site partner-hub provisioning through ceremony.PartnerSiteParticipant,
//     followed by the site_staged and marketing_domain_ready/domains_ready
//     gates
//   - optional ERP-domain readiness polling through ERPDomainProbe, followed
//     by the erp_domain_ready gate
//
// Every participant call is replay-safe: gates already recorded are never
// re-executed, participant idempotency keys are deterministic, and no
// participant is contacted while a run is cancelled, archived, or gated.
// Transient failures are recorded in the lease metadata with exponential
// backoff and bounded retries; exhausted or contract failures transition the
// run to failed with terminal worker metadata so it is never retried forever.
//
// No schema change is required. Worker lease/retry metadata lives under the
// namespaced readiness_json key "partner_worker" and is preserved by the
// ceremony transitions. All worker SQL is intentionally contained in this
// self-contained package using the passed store pool; the package does not
// import GORM or database/sql and never imports another module's internals.
package partnerworker
