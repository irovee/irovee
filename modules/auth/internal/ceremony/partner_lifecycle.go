package ceremony

// Partner onboarding run lifecycle: draft update, submit, workflow approval
// and rejection via readiness receipts, readiness gating, cancel/retry,
// control-plane provisioning, and optimistic-versioned transitions. Legacy
// predicates and fail-closed checks are preserved verbatim; partner, tenant,
// and actor authority come only from trusted caller context.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrPartnerOnboardingNotFound           = errors.New("ceremony: partner onboarding not found")
	ErrPartnerOnboardingVersionStale       = errors.New("ceremony: partner onboarding version is stale")
	ErrPartnerOnboardingInvalidTransition  = errors.New("ceremony: invalid partner onboarding transition")
	ErrPartnerOnboardingReceiptForbidden   = errors.New("ceremony: readiness receipt was not issued by the owning module")
	ErrPartnerOnboardingReceiptInvalid     = errors.New("ceremony: readiness receipt is incomplete or invalid")
	ErrPartnerOnboardingReceiptConflict    = errors.New("ceremony: readiness receipt conflicts with the governed onboarding run")
	ErrPartnerOnboardingPortUnavailable    = errors.New("ceremony: partner onboarding participant port is not configured")
	ErrPartnerOnboardingProvisioningFailed = errors.New("ceremony: partner control-plane provisioning failed")
)

var requiredPartnerReadiness = []string{
	"workflow_approved", "catalog_packages", "auth_control_plane",
	"billing_authorizations", "admin_accepted", "site_staged",
	"marketing_domain_ready", "erp_domain_ready",
}

// PartnerOnboardingCommandRequest is the expected-version command input.
type PartnerOnboardingCommandRequest struct {
	ExpectedVersion int
	Reason          string
}

// PartnerOnboardingUpdateRequest replaces a draft at an expected version.
type PartnerOnboardingUpdateRequest struct {
	ExpectedVersion int
	Draft           PartnerOnboardingDraft
}

// PartnerOnboardingReadinessRequest records one owning-module readiness
// receipt for a gate.
type PartnerOnboardingReadinessRequest struct {
	ExpectedVersion int
	Gate            string
	Ready           bool
	Receipt         map[string]any
}

// PartnerOnboardingService owns the complete onboarding run lifecycle.
type PartnerOnboardingService struct {
	store        *store.Store
	now          func() time.Time
	audit        PartnerLifecycleAuditHook
	billing      PartnerBillingParticipant
	site         PartnerSiteParticipant
	controlPlane PartnerControlPlaneProvisioner
}

// PartnerOnboardingOption customizes the onboarding lifecycle service.
type PartnerOnboardingOption func(*PartnerOnboardingService)

func WithPartnerOnboardingClock(now func() time.Time) PartnerOnboardingOption {
	return func(s *PartnerOnboardingService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithPartnerOnboardingAuditHook(hook PartnerLifecycleAuditHook) PartnerOnboardingOption {
	return func(s *PartnerOnboardingService) { s.audit = hook }
}

// WithPartnerOnboardingBilling attaches the Billing participant port.
func WithPartnerOnboardingBilling(p PartnerBillingParticipant) PartnerOnboardingOption {
	return func(s *PartnerOnboardingService) { s.billing = p }
}

// WithPartnerOnboardingSite attaches the Site participant port.
func WithPartnerOnboardingSite(p PartnerSiteParticipant) PartnerOnboardingOption {
	return func(s *PartnerOnboardingService) { s.site = p }
}

// WithPartnerOnboardingControlPlane attaches the control-plane provisioner.
func WithPartnerOnboardingControlPlane(p PartnerControlPlaneProvisioner) PartnerOnboardingOption {
	return func(s *PartnerOnboardingService) { s.controlPlane = p }
}

// NewPartnerOnboardingService builds the lifecycle service.
func NewPartnerOnboardingService(st *store.Store, opts ...PartnerOnboardingOption) (*PartnerOnboardingService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	svc := &PartnerOnboardingService{store: st, now: func() time.Time { return time.Now().UTC() }}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

// Participant is an alias kept intentionally unexported? no - remove below.

func (s *PartnerOnboardingService) clock() time.Time {
	if s == nil || s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func partnerOnboardingRunFromRow(row *store.PartnerOnboardingRunRow) *PartnerOnboardingRun {
	if row == nil {
		return nil
	}
	draft := row.Draft
	if draft == nil {
		draft = map[string]any{}
	}
	readiness := row.Readiness
	if readiness == nil {
		readiness = map[string]any{}
	}
	return &PartnerOnboardingRun{
		ID: row.ID, PartnerID: row.PartnerID, ActorID: row.ActorID,
		Status: row.Status, Version: row.Version, RequestDigest: row.RequestDigest,
		Draft: draft, Readiness: readiness,
		OnboardingJourneyID: row.OnboardingJourneyID,
		WorkflowInstanceID:  row.WorkflowInstanceID,
		ApplicationID:       row.ApplicationID,
		SiteID:              row.SiteID,
		FailureCode:         row.FailureCode,
		FailureMessage:      row.FailureMessage,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
	}
}

func createPartnerOnboardingDraft(ctx context.Context, st *store.Store, actorID string, input PartnerOnboardingDraft, now time.Time, hook PartnerLifecycleAuditHook) (*PartnerOnboardingRun, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return nil, fmt.Errorf("%w: platform administrator is required", ErrPartnerOnboardingInvalid)
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	now = now.UTC()
	draft, digest, err := normalizePartnerOnboardingDraft(input)
	if err != nil {
		return nil, err
	}
	runID, err := newV7(now)
	if err != nil {
		return nil, err
	}
	partnerID, err := newV7(now)
	if err != nil {
		return nil, err
	}
	run := store.PartnerOnboardingDraftRow{
		ID: runID, PartnerID: partnerID, ActorID: actorID, Status: "draft",
		Version: 1, RequestDigest: digest, Draft: draft, Readiness: map[string]any{},
		CreatedAt: now, UpdatedAt: now,
	}
	tx, err := st.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	name, _ := draft["partner_name"].(string)
	slug, _ := draft["partner_slug"].(string)
	if err := st.CreatePartnerOnboardingDraft(ctx, tx, run, name, slug, actorID, now); err != nil {
		if constraint := store.PartnerUniqueViolationConstraint(err); strings.Contains(constraint, "slug") || strings.Contains(err.Error(), "slug") {
			return nil, ErrPartnerOnboardingSlugConflict
		}
		return nil, err
	}
	if err := emitPartnerLifecycleEvent(ctx, hook, tx, PartnerLifecycleEvent{
		Action: "auth.partner_onboarding.draft_created", ActorID: actorID,
		TargetType: "partner_onboarding_run", TargetID: run.ID, PartnerID: partnerID,
		OnboardingID: run.ID, OccurredAt: now,
		Metadata: map[string]any{"partner_id": partnerID, "request_digest": digest},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return &PartnerOnboardingRun{
		ID: run.ID, PartnerID: run.PartnerID, ActorID: run.ActorID, Status: run.Status,
		Version: run.Version, RequestDigest: run.RequestDigest, Draft: run.Draft,
		Readiness: run.Readiness, CreatedAt: run.CreatedAt, UpdatedAt: run.UpdatedAt,
	}, nil
}

// CreateDraft creates the partner registry row and its draft run atomically.
func (s *PartnerOnboardingService) CreateDraft(ctx context.Context, actorID string, input PartnerOnboardingDraft) (*PartnerOnboardingRun, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("ceremony: store is required")
	}
	return createPartnerOnboardingDraft(ctx, s.store, actorID, input, s.clock(), s.audit)
}

// Create is an alias for CreateDraft.
func (s *PartnerOnboardingService) Create(ctx context.Context, actorID string, input PartnerOnboardingDraft) (*PartnerOnboardingRun, error) {
	return s.CreateDraft(ctx, actorID, input)
}

// List returns onboarding runs newest first.
func (s *PartnerOnboardingService) List(ctx context.Context) ([]PartnerOnboardingRun, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("ceremony: store is required")
	}
	rows, err := s.store.ListPartnerOnboardingRunRows(ctx, s.store.Pool())
	if err != nil {
		return nil, err
	}
	out := make([]PartnerOnboardingRun, 0, len(rows))
	for i := range rows {
		run := partnerOnboardingRunFromRow(&rows[i])
		out = append(out, *run)
	}
	return out, nil
}

// Get returns one onboarding run or ErrPartnerOnboardingNotFound.
func (s *PartnerOnboardingService) Get(ctx context.Context, id string) (*PartnerOnboardingRun, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("ceremony: store is required")
	}
	row, err := s.store.LoadPartnerOnboardingRun(ctx, s.store.Pool(), strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrPartnerOnboardingNotFound
	}
	return partnerOnboardingRunFromRow(row), nil
}

// Update replaces the canonical draft at the expected version while the run
// is draft or rejected; the request digest and version advance together.
func (s *PartnerOnboardingService) Update(ctx context.Context, id, actorID string, req PartnerOnboardingUpdateRequest) (*PartnerOnboardingRun, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("ceremony: store is required")
	}
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return nil, fmt.Errorf("%w: platform administrator is required", ErrPartnerOnboardingInvalid)
	}
	draft, digest, err := normalizePartnerOnboardingDraft(req.Draft)
	if err != nil {
		return nil, err
	}
	if req.ExpectedVersion < 1 {
		return nil, ErrPartnerOnboardingVersionStale
	}
	now := s.clock()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	row, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrPartnerOnboardingNotFound
	}
	if row.Version != req.ExpectedVersion {
		return nil, ErrPartnerOnboardingVersionStale
	}
	if row.Status != "draft" && row.Status != "rejected" {
		return nil, fmt.Errorf("%w: partner onboarding draft is locked in status %q", ErrPartnerOnboardingInvalidTransition, row.Status)
	}
	ok, err := s.store.UpdatePartnerOnboardingDraft(ctx, tx, row.ID, row.Version, draft, digest, actorID, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrPartnerOnboardingVersionStale
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: "auth.partner_onboarding.draft_updated", ActorID: actorID,
		TargetType: "partner_onboarding_run", TargetID: row.ID, PartnerID: row.PartnerID,
		OnboardingID: row.ID, OccurredAt: now,
		Metadata: map[string]any{"partner_id": row.PartnerID, "request_digest": digest},
	}); err != nil {
		return nil, err
	}
	updated, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, row.ID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return partnerOnboardingRunFromRow(updated), nil
}

// Submit transitions draft or rejected runs to pending_approval.
func (s *PartnerOnboardingService) Submit(ctx context.Context, id, actorID string, req PartnerOnboardingCommandRequest) (*PartnerOnboardingRun, error) {
	return s.transition(ctx, id, actorID, req.ExpectedVersion,
		[]string{"draft", "rejected"}, "pending_approval",
		"auth.partner_onboarding.submitted", "", "")
}

// Retry transitions a failed run back to provisioning.
func (s *PartnerOnboardingService) Retry(ctx context.Context, id, actorID string, req PartnerOnboardingCommandRequest) (*PartnerOnboardingRun, error) {
	return s.transition(ctx, id, actorID, req.ExpectedVersion,
		[]string{"failed"}, "provisioning",
		"auth.partner_onboarding.retry_requested", "", "")
}

// Cancel transitions a non-terminal run to cancelled and archives the
// provisional partner for full onboarding runs (never marketing-site runs).
func (s *PartnerOnboardingService) Cancel(ctx context.Context, id, actorID string, req PartnerOnboardingCommandRequest) (*PartnerOnboardingRun, error) {
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, fmt.Errorf("%w: cancellation reason is required", ErrPartnerOnboardingInvalid)
	}
	return s.transition(ctx, id, actorID, req.ExpectedVersion,
		[]string{"draft", "pending_approval", "provisioning", "waiting_readiness", "failed", "rejected"},
		"cancelled", "auth.partner_onboarding.cancelled", "cancelled", reason)
}

func (s *PartnerOnboardingService) transition(ctx context.Context, id, actorID string, expectedVersion int, allowed []string, target, action, failureCode, failureMessage string) (*PartnerOnboardingRun, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("ceremony: store is required")
	}
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return nil, fmt.Errorf("%w: platform administrator is required", ErrPartnerOnboardingInvalid)
	}
	if expectedVersion < 1 {
		return nil, ErrPartnerOnboardingVersionStale
	}
	now := s.clock()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	row, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrPartnerOnboardingNotFound
	}
	if row.Version != expectedVersion {
		return nil, ErrPartnerOnboardingVersionStale
	}
	if !partnerContains(allowed, row.Status) {
		return nil, fmt.Errorf("%w: cannot transition from %q to %q", ErrPartnerOnboardingInvalidTransition, row.Status, target)
	}
	ok, err := s.store.TransitionPartnerOnboardingRun(ctx, tx, row.ID, row.Version, target, failureCode, failureMessage, row.Readiness, actorID, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrPartnerOnboardingVersionStale
	}
	if target == "cancelled" && shouldArchivePartnerOnCancel(row.Draft) {
		if err := s.store.UpdatePartnerOnboardingPartnerStatus(ctx, tx, row.PartnerID, "archived", actorID, now); err != nil {
			return nil, err
		}
	}
	metadata := map[string]any{"partner_id": row.PartnerID, "from": row.Status, "to": target, "request_digest": row.RequestDigest}
	if target == "pending_approval" || target == "provisioning" {
		metadata["draft"] = row.Draft
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: action, ActorID: actorID,
		TargetType: "partner_onboarding_run", TargetID: row.ID, PartnerID: row.PartnerID,
		OnboardingID: row.ID, OccurredAt: now, Metadata: metadata,
	}); err != nil {
		return nil, err
	}
	updated, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, row.ID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return partnerOnboardingRunFromRow(updated), nil
}

func shouldArchivePartnerOnCancel(draft map[string]any) bool {
	return valueString(draft["onboarding_scope"]) != "marketing_site"
}

// Approve records an approved workflow readiness receipt.
func (s *PartnerOnboardingService) Approve(ctx context.Context, id, actorID string, req PartnerOnboardingReadinessRequest) (*PartnerOnboardingRun, error) {
	req.Gate = "workflow_approved"
	req.Ready = true
	return s.RecordReadiness(ctx, id, actorID, "workflow", req)
}

// Reject records a rejected workflow readiness outcome.
func (s *PartnerOnboardingService) Reject(ctx context.Context, id, actorID string, req PartnerOnboardingReadinessRequest) (*PartnerOnboardingRun, error) {
	req.Gate = "workflow_approved"
	req.Ready = false
	return s.RecordReadiness(ctx, id, actorID, "workflow", req)
}

// RecordReadiness validates and records one owning-module readiness receipt,
// advancing the run state machine (pending_approval -> provisioning /
// waiting_readiness / rejected / failed, and completed when every gate is
// ready) under optimistic versioning.
func (s *PartnerOnboardingService) RecordReadiness(ctx context.Context, id, actorID, issuer string, req PartnerOnboardingReadinessRequest) (*PartnerOnboardingRun, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("ceremony: store is required")
	}
	actorID = strings.TrimSpace(actorID)
	issuer = strings.TrimSpace(issuer)
	if actorID == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrPartnerOnboardingInvalid)
	}
	gate := strings.TrimSpace(req.Gate)
	if !partnerContains(requiredPartnerReadiness, gate) && gate != "domains_ready" {
		return nil, fmt.Errorf("%w: unknown partner onboarding readiness gate", ErrPartnerOnboardingInvalid)
	}
	if req.ExpectedVersion < 1 {
		return nil, ErrPartnerOnboardingVersionStale
	}
	if req.Receipt == nil {
		req.Receipt = map[string]any{}
	}
	now := s.clock()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	row, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrPartnerOnboardingNotFound
	}
	if row.Version != req.ExpectedVersion {
		return nil, ErrPartnerOnboardingVersionStale
	}
	if strings.TrimSpace(valueString(req.Receipt["onboarding_ref"])) != row.ID ||
		!strings.EqualFold(strings.TrimSpace(valueString(req.Receipt["onboarding_digest"])), row.RequestDigest) {
		return nil, fmt.Errorf("%w: onboarding readiness receipt identity or digest mismatch", ErrPartnerOnboardingReceiptConflict)
	}
	if err := validatePartnerReadinessReceipt(gate, issuer, req.Ready, row.Draft, req.Receipt); err != nil {
		return nil, err
	}
	if gate == "workflow_approved" && req.Ready && valueString(req.Receipt["outcome"]) != "approved" {
		return nil, fmt.Errorf("%w: workflow readiness requires an approved outcome", ErrPartnerOnboardingReceiptConflict)
	}
	if row.Status == "pending_approval" && gate != "workflow_approved" {
		return nil, fmt.Errorf("%w: workflow approval must be recorded first", ErrPartnerOnboardingReceiptConflict)
	}
	if row.Status != "pending_approval" && row.Status != "provisioning" && row.Status != "waiting_readiness" {
		return nil, fmt.Errorf("%w: partner onboarding does not accept readiness receipts in status %q", ErrPartnerOnboardingReceiptConflict, row.Status)
	}
	if row.Readiness == nil {
		row.Readiness = map[string]any{}
	}
	row.Readiness[gate] = map[string]any{
		"ready": req.Ready, "receipt": req.Receipt,
		"recorded_at": now.Format(time.RFC3339Nano),
	}
	status, failureCode, failureMessage := "waiting_readiness", "", ""
	if gate == "workflow_approved" && req.Ready {
		status = "provisioning"
	} else if gate == "workflow_approved" {
		status, failureCode, failureMessage = "rejected", "workflow_rejected", valueString(req.Receipt["reason"])
	} else if !req.Ready {
		status, failureCode, failureMessage = "failed", "participant_not_ready", valueString(req.Receipt["reason"])
	}
	ok, err := s.store.TransitionPartnerOnboardingRun(ctx, tx, row.ID, row.Version, status, failureCode, failureMessage, row.Readiness, actorID, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrPartnerOnboardingVersionStale
	}
	workflowID, applicationID, siteID := "", "", ""
	switch gate {
	case "workflow_approved":
		workflowID = strings.TrimSpace(valueString(req.Receipt["workflow_instance_id"]))
	case "auth_control_plane":
		applicationID = strings.TrimSpace(valueString(req.Receipt["application_id"]))
	case "site_staged":
		siteID = strings.TrimSpace(valueString(req.Receipt["site_id"]))
	}
	if err := s.store.AttachPartnerOnboardingResourceRefs(ctx, tx, row.ID, workflowID, applicationID, siteID, actorID, now); err != nil {
		return nil, err
	}
	readinessMetadata := map[string]any{
		"gate": gate, "ready": req.Ready, "issuer": issuer,
		"request_digest":       row.RequestDigest,
		"workflow_instance_id": workflowID, "application_id": applicationID, "site_id": siteID,
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: "auth.partner_onboarding.readiness_recorded", ActorID: actorID,
		TargetType: "partner_onboarding_run", TargetID: row.ID, PartnerID: row.PartnerID,
		OnboardingID: row.ID, OccurredAt: now, Metadata: readinessMetadata,
	}); err != nil {
		return nil, err
	}
	out, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, row.ID)
	if err != nil {
		return nil, err
	}
	if allPartnerGatesReady(out.Draft, out.Readiness) {
		ok, err := s.store.TransitionPartnerOnboardingRun(ctx, tx, out.ID, out.Version, "completed", "", "", out.Readiness, actorID, now)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrPartnerOnboardingVersionStale
		}
		if err := s.store.UpdatePartnerOnboardingPartnerStatus(ctx, tx, out.PartnerID, "active", actorID, now); err != nil {
			return nil, err
		}
		if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
			Action: "auth.partner.activated", ActorID: actorID,
			TargetType: "partner", TargetID: out.PartnerID, PartnerID: out.PartnerID,
			OnboardingID: out.ID, OccurredAt: now,
			Metadata: map[string]any{"onboarding_id": out.ID, "request_digest": out.RequestDigest},
		}); err != nil {
			return nil, err
		}
		out, err = s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, out.ID)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return partnerOnboardingRunFromRow(out), nil
}

func validatePartnerReadinessReceipt(gate, issuer string, ready bool, draft, receipt map[string]any) error {
	expectedIssuer := map[string]string{
		"workflow_approved": "workflow", "catalog_packages": "catalog",
		"auth_control_plane": "auth", "billing_authorizations": "billing",
		"admin_accepted": "auth", "site_staged": "site",
		"domains_ready": "site", "marketing_domain_ready": "site",
		"erp_domain_ready": "auth",
	}[gate]
	if strings.TrimSpace(issuer) != expectedIssuer || valueString(receipt["issuer"]) != expectedIssuer {
		return fmt.Errorf("%w: gate %s requires issuer %s", ErrPartnerOnboardingReceiptForbidden, gate, expectedIssuer)
	}
	if !ready {
		return nil
	}
	required := map[string][]string{
		"workflow_approved":      {"workflow_instance_id", "outcome"},
		"catalog_packages":       {"package_snapshot_refs"},
		"auth_control_plane":     {"application_id", "oauth_client_id", "erp_hostname"},
		"billing_authorizations": {"authorization_refs"},
		"admin_accepted":         {"admin_user_id", "invite_id"},
		"site_staged":            {"site_id", "platform_hostname"},
	}
	for _, key := range required[gate] {
		value, exists := receipt[key]
		if !exists || value == nil || (valueString(value) == "" && !isNonEmptyPartnerReceiptList(value)) {
			return fmt.Errorf("%w: readiness receipt is incomplete for gate %s", ErrPartnerOnboardingReceiptInvalid, gate)
		}
	}
	if gate == "domains_ready" || gate == "marketing_domain_ready" || gate == "erp_domain_ready" {
		purpose := ""
		if gate == "marketing_domain_ready" {
			purpose = "marketing"
		}
		if gate == "erp_domain_ready" {
			purpose = "erp"
		}
		if err := validatePartnerDomainReadiness(draft, receipt, purpose); err != nil {
			return err
		}
	}
	if gate == "catalog_packages" {
		if err := validatePartnerPackageReadiness(draft, receipt); err != nil {
			return err
		}
	}
	return nil
}

func validatePartnerPackageReadiness(draft, receipt map[string]any) error {
	requested := partnerReceiptObjects(draft["package_versions"])
	resolved := partnerReceiptObjects(receipt["package_snapshot_refs"])
	if len(requested) == 0 || len(resolved) != len(requested) {
		return fmt.Errorf("%w: Catalog readiness must resolve every selected package exactly once", ErrPartnerOnboardingReceiptConflict)
	}
	wanted, seen := map[string]string{}, map[string]bool{}
	for _, item := range requested {
		wanted[valueString(item["package_version_ref"])] = strings.ToLower(valueString(item["snapshot_digest"]))
	}
	for _, item := range resolved {
		ref := valueString(item["package_version_ref"])
		digest := strings.ToLower(valueString(item["snapshot_digest"]))
		if wanted[ref] == "" || wanted[ref] != digest || seen[ref] || valueString(item["status"]) != "published" {
			return fmt.Errorf("%w: Catalog package receipt changed an immutable selection", ErrPartnerOnboardingReceiptConflict)
		}
		seen[ref] = true
	}
	return nil
}

func validatePartnerDomainReadiness(draft, receipt map[string]any, purpose string) error {
	requested := partnerReceiptObjects(draft["domains"])
	if purpose != "" {
		filtered := make([]map[string]any, 0, len(requested))
		for _, domain := range requested {
			if valueString(domain["purpose"]) == purpose {
				filtered = append(filtered, domain)
			}
		}
		requested = filtered
	}
	if len(requested) == 0 {
		if strings.TrimSpace(valueString(receipt["platform_hostname"])) == "" &&
			strings.TrimSpace(valueString(receipt["effective_hostname"])) == "" {
			return fmt.Errorf("%w: platform hostname is required when no custom domain was requested", ErrPartnerOnboardingReceiptInvalid)
		}
		return nil
	}
	raw := partnerReceiptObjects(receipt["domain_receipts"])
	if len(raw) != len(requested) {
		return fmt.Errorf("%w: domain readiness must cover every requested domain exactly once", ErrPartnerOnboardingReceiptConflict)
	}
	wanted, seen := map[string]bool{}, map[string]bool{}
	for _, domain := range requested {
		wanted[valueString(domain["hostname"])] = true
	}
	for _, domain := range raw {
		host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(valueString(domain["hostname"])), "."))
		if !wanted[host] || seen[host] || valueString(domain["verification_status"]) != "verified" ||
			valueString(domain["routing_status"]) != "ready" || valueString(domain["tls_status"]) != "ready" {
			return fmt.Errorf("%w: domain ownership, routing, and TLS must be ready for every requested domain", ErrPartnerOnboardingReceiptConflict)
		}
		seen[host] = true
	}
	return nil
}

func partnerReceiptObjects(value any) []map[string]any {
	switch values := value.(type) {
	case []map[string]any:
		return values
	case []any:
		out := make([]map[string]any, 0, len(values))
		for _, value := range values {
			item, ok := value.(map[string]any)
			if !ok {
				return nil
			}
			out = append(out, item)
		}
		return out
	default:
		return nil
	}
}

func isNonEmptyPartnerReceiptList(value any) bool {
	switch values := value.(type) {
	case []any:
		return len(values) > 0
	case []string:
		return len(values) > 0
	default:
		return false
	}
}

func allPartnerGatesReady(draft, readiness map[string]any) bool {
	gates := requiredPartnerReadiness
	if _, versioned := draft["domain_contract_version"]; !versioned {
		gates = []string{"workflow_approved", "catalog_packages", "auth_control_plane", "billing_authorizations", "admin_accepted", "site_staged", "domains_ready"}
	}
	if valueString(draft["onboarding_scope"]) == "marketing_site" {
		gates = []string{"catalog_packages", "site_staged", "domains_ready"}
	}
	for _, gate := range gates {
		item, ok := readiness[gate].(map[string]any)
		if !ok {
			return false
		}
		ready, _ := item["ready"].(bool)
		if !ready {
			return false
		}
	}
	return true
}

func readinessGateReady(readiness map[string]any, gate string) bool {
	state, _ := readiness[gate].(map[string]any)
	ready, _ := state["ready"].(bool)
	return ready
}

// GeneratedPartnerBaseDomain resolves the marketing base domain for an
// onboarding draft: an explicit marketing hostname wins, otherwise
// <slug>.<suffix> is generated. Missing slug or suffix fails closed.
func GeneratedPartnerBaseDomain(draft map[string]any, suffix string) string {
	values := partnerReceiptObjects(draft["domains"])
	for _, item := range values {
		if valueString(item["purpose"]) == "marketing" {
			if host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(valueString(item["hostname"])), ".")); host != "" {
				return host
			}
		}
	}
	slug := strings.ToLower(strings.TrimSpace(valueString(draft["partner_slug"])))
	suffix = strings.Trim(strings.ToLower(strings.TrimSpace(suffix)), ".")
	if slug == "" || suffix == "" || !partnerOnboardingSlugPattern.MatchString(slug) {
		return ""
	}
	return slug + "." + suffix
}

// ProvisionControlPlane starts the Auth-owned application control plane for a
// pinned, approved onboarding run. Partner and tenant authority are resolved
// from the run; provisioning failures transition the run to failed under the
// same optimistic version guard.
func (s *PartnerOnboardingService) ProvisionControlPlane(ctx context.Context, id, actorID, idempotencyKey string, expectedVersion int) (*PartnerControlPlaneReceipt, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("ceremony: store is required")
	}
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrPartnerOnboardingInvalid)
	}
	if expectedVersion < 1 {
		return nil, ErrPartnerOnboardingVersionStale
	}
	row, err := s.store.LoadPartnerOnboardingRun(ctx, s.store.Pool(), id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrPartnerOnboardingNotFound
	}
	if row.Version != expectedVersion {
		return nil, ErrPartnerOnboardingVersionStale
	}
	if row.Status != "provisioning" && row.Status != "waiting_readiness" {
		return nil, fmt.Errorf("%w: partner onboarding version is stale or not provisioning", ErrPartnerOnboardingInvalidTransition)
	}
	if !readinessGateReady(row.Readiness, "workflow_approved") || !readinessGateReady(row.Readiness, "catalog_packages") {
		return nil, fmt.Errorf("%w: workflow and Catalog readiness are required before Auth provisioning", ErrPartnerOnboardingReceiptConflict)
	}
	if s.controlPlane == nil {
		return nil, ErrPartnerOnboardingPortUnavailable
	}
	name, _ := row.Draft["partner_name"].(string)
	slug, _ := row.Draft["partner_slug"].(string)
	adminName, _ := row.Draft["admin_name"].(string)
	adminEmail, _ := row.Draft["admin_email"].(string)
	baseDomain := GeneratedPartnerBaseDomain(row.Draft, os.Getenv("AUTH_PARTNER_PLATFORM_SUFFIX"))
	if baseDomain == "" {
		return nil, fmt.Errorf("%w: partner marketing base domain is required", ErrPartnerOnboardingInvalid)
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" {
		idempotencyKey = "partner-control-plane:" + row.ID + ":" + row.RequestDigest
	}
	receipt, provisionErr := s.controlPlane.ProvisionPartnerControlPlane(ctx, PartnerControlPlaneProvisionRequest{
		OnboardingRef: row.ID, OnboardingDigest: row.RequestDigest,
		PartnerRef: row.PartnerID, PartnerSlug: slug, PartnerName: name,
		AdminName: adminName, AdminEmail: adminEmail,
		BaseDomain: baseDomain, Draft: row.Draft, IdempotencyKey: idempotencyKey,
	})
	if provisionErr != nil {
		if err := s.failProvisioning(ctx, row.ID, actorID, expectedVersion, "control_plane_provisioning_failed", truncatePartnerMessage(provisionErr.Error(), 512)); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", ErrPartnerOnboardingProvisioningFailed, provisionErr)
	}
	if strings.TrimSpace(receipt.OnboardingRef) != row.ID ||
		!strings.EqualFold(strings.TrimSpace(receipt.OnboardingDigest), row.RequestDigest) ||
		!partnerIsUUIDValue(receipt.ApplicationID) {
		return nil, fmt.Errorf("%w: control-plane receipt identity mismatch", ErrPartnerOnboardingReceiptConflict)
	}
	if strings.TrimSpace(receipt.Status) == "" {
		return nil, fmt.Errorf("%w: control-plane receipt status is required", ErrPartnerOnboardingReceiptInvalid)
	}
	if strings.EqualFold(strings.TrimSpace(receipt.Status), "failed") || strings.EqualFold(strings.TrimSpace(receipt.Status), "error") {
		if err := s.failProvisioning(ctx, row.ID, actorID, expectedVersion, "control_plane_provisioning_failed", "control plane provisioning reported failure"); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%w: control plane provisioning reported failure", ErrPartnerOnboardingProvisioningFailed)
	}
	now := s.clock()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	locked, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, row.ID)
	if err != nil {
		return nil, err
	}
	if locked == nil {
		return nil, ErrPartnerOnboardingNotFound
	}
	if locked.Version != expectedVersion {
		return nil, ErrPartnerOnboardingVersionStale
	}
	if locked.Status != "provisioning" && locked.Status != "waiting_readiness" {
		return nil, fmt.Errorf("%w: partner onboarding is no longer provisioning", ErrPartnerOnboardingInvalidTransition)
	}
	if err := s.store.AttachPartnerOnboardingResourceRefs(ctx, tx, locked.ID, "", receipt.ApplicationID, "", actorID, now); err != nil {
		return nil, err
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: "auth.partner_onboarding.control_plane_provisioned", ActorID: actorID,
		TargetType: "partner_onboarding_run", TargetID: locked.ID, PartnerID: locked.PartnerID,
		OnboardingID: locked.ID, OccurredAt: now,
		Metadata: map[string]any{
			"partner_id": locked.PartnerID, "request_digest": locked.RequestDigest,
			"application_id": receipt.ApplicationID, "oauth_client_id": receipt.OAuthClientID,
			"control_plane_status": receipt.Status,
		},
	}); err != nil {
		return nil, err
	}
	updated, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, locked.ID)
	if err != nil {
		return nil, err
	}
	if updated.ApplicationID == "" {
		updated.ApplicationID = receipt.ApplicationID
	}
	if allPartnerGatesReady(updated.Draft, updated.Readiness) {
		ok, err := s.store.TransitionPartnerOnboardingRun(ctx, tx, updated.ID, updated.Version, "completed", "", "", updated.Readiness, actorID, now)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrPartnerOnboardingVersionStale
		}
		if err := s.store.UpdatePartnerOnboardingPartnerStatus(ctx, tx, updated.PartnerID, "active", actorID, now); err != nil {
			return nil, err
		}
		if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
			Action: "auth.partner.activated", ActorID: actorID,
			TargetType: "partner", TargetID: updated.PartnerID, PartnerID: updated.PartnerID,
			OnboardingID: updated.ID, OccurredAt: now,
			Metadata: map[string]any{"onboarding_id": updated.ID, "request_digest": updated.RequestDigest},
		}); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return &receipt, nil
}

func (s *PartnerOnboardingService) failProvisioning(ctx context.Context, id, actorID string, expectedVersion int, failureCode, failureMessage string) error {
	now := s.clock()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	row, err := s.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, id)
	if err != nil {
		return err
	}
	if row == nil {
		return ErrPartnerOnboardingNotFound
	}
	if row.Version != expectedVersion {
		return ErrPartnerOnboardingVersionStale
	}
	if row.Status != "provisioning" && row.Status != "waiting_readiness" {
		return fmt.Errorf("%w: partner onboarding is no longer provisioning", ErrPartnerOnboardingInvalidTransition)
	}
	ok, err := s.store.TransitionPartnerOnboardingRun(ctx, tx, row.ID, row.Version, "failed", failureCode, failureMessage, row.Readiness, actorID, now)
	if err != nil {
		return err
	}
	if !ok {
		return ErrPartnerOnboardingVersionStale
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: "auth.partner_onboarding.provisioning_failed", ActorID: actorID,
		TargetType: "partner_onboarding_run", TargetID: row.ID, PartnerID: row.PartnerID,
		OnboardingID: row.ID, OccurredAt: now,
		Metadata: map[string]any{
			"partner_id": row.PartnerID, "from": row.Status, "to": "failed",
			"request_digest": row.RequestDigest,
			"failure_code":   failureCode, "failure_message": failureMessage,
		},
	}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

func partnerContains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func valueString(value any) string {
	text, _ := value.(string)
	return text
}

func truncatePartnerMessage(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return value[:limit]
}

// FailProvisioning explicitly transitions a provisioning run to failed for
// participant/out-of-band failures that cannot record a readiness receipt.
func (s *PartnerOnboardingService) FailProvisioning(ctx context.Context, id, actorID string, expectedVersion int, failureCode, failureMessage string) (*PartnerOnboardingRun, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("ceremony: store is required")
	}
	actorID = strings.TrimSpace(actorID)
	failureCode = strings.TrimSpace(failureCode)
	if actorID == "" || failureCode == "" {
		return nil, fmt.Errorf("%w: actor and failure code are required", ErrPartnerOnboardingInvalid)
	}
	if err := s.failProvisioning(ctx, strings.TrimSpace(id), actorID, expectedVersion, failureCode, truncatePartnerMessage(failureMessage, 512)); err != nil {
		return nil, err
	}
	row, err := s.store.LoadPartnerOnboardingRun(ctx, s.store.Pool(), id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrPartnerOnboardingNotFound
	}
	return partnerOnboardingRunFromRow(row), nil
}
