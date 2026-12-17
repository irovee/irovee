package ceremony

// Module purge-lite ceremony: idempotent purge job creation, leased
// dispatch through a port (no cross-schema writes), immutable terminal
// evidence, idempotent event inbox replay, cancellation/retry, and tenant
// scoped reads.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrModulePurgeInvalidRequest = errors.New("ceremony: module purge request is invalid")
	ErrModulePurgeForbidden      = errors.New("ceremony: module purge context is forbidden")
	ErrModulePurgeNotFound       = errors.New("ceremony: module purge job not found")
	ErrModulePurgeConflict       = errors.New("ceremony: module purge job state transition is not allowed")
	ErrModulePurgePortMissing    = errors.New("ceremony: module purge dispatch port is not configured")
)

type ModulePurgeDispatchEvent struct {
	EventID    string
	EventType  string
	JobID      string
	AttemptID  string
	Generation int
	TenantID   string
	AppID      string
	ModuleKey  string
	DueAt      time.Time
	OccurredAt time.Time
}

// ModulePurgeDispatchPort publishes purge-requested events. Implementations
// must not perform cross-schema writes; they only relay the lifecycle event.
type ModulePurgeDispatchPort interface {
	PublishModulePurgeRequested(context.Context, ModulePurgeDispatchEvent) error
}

// ModuleTenantAppResolver resolves a tenant to its owning App.
type ModuleTenantAppResolver interface {
	ResolveTenantAppID(context.Context, string) (string, error)
}

type ModulePurgeRepository interface {
	CreateModulePurgeJob(context.Context, string, string, string, string, string, time.Time, time.Time) (store.ModulePurgeJob, error)
	ListModulePurgeJobs(context.Context, string) ([]store.ModulePurgeJob, error)
	GetModulePurgeJob(context.Context, string, string) (store.ModulePurgeJob, error)
	CancelModulePurgeJob(context.Context, string, string, string, string, time.Time) (store.ModulePurgeJob, error)
	RetryModulePurgeJob(context.Context, string, string, string, string, time.Time) (store.ModulePurgeJob, error)
	ClaimDueModulePurgeJob(context.Context, time.Time, time.Duration) (store.ModulePurgeJob, bool, error)
	MarkModulePurgeDispatched(context.Context, string, time.Time) error
	MarkModulePurgePublishFailed(context.Context, store.ModulePurgeJob, error, int, time.Time) error
	MarkModulePurgeCompletedLocal(context.Context, string, string, string, string, string, time.Time) error
	RecordModulePurgeInboxEvent(context.Context, string, string, string, time.Time) (bool, error)
	RecordModulePurgeTerminalEvidence(context.Context, store.ModulePurgeTerminalEvidence, time.Time) (store.ModulePurgeTerminalRecord, error)
	ListModulePurgeTerminalEvidence(context.Context, string, string) ([]store.ModulePurgeTerminalEvidence, error)
	ListModulePurgeInboxEventsForJob(context.Context, string) ([]store.ModulePurgeEventInbox, error)
}

type ModulePurgeTerminalInput struct {
	EventID               string    `json:"event_id"`
	JobID                 string    `json:"job_id"`
	AttemptID             string    `json:"attempt_id,omitempty"`
	EventType             string    `json:"event_type"`
	Outcome               string    `json:"outcome"`
	SourceModule          string    `json:"source_module"`
	ManifestVersion       string    `json:"manifest_version"`
	ManifestHash          string    `json:"manifest_hash"`
	ResultDigest          string    `json:"result_digest"`
	DeletedRows           int64     `json:"deleted_rows"`
	AnonymizedRows        int64     `json:"anonymized_rows"`
	RetainedRows          int64     `json:"retained_rows"`
	RetentionEvidenceRefs []string  `json:"retention_evidence_refs"`
	FailedStep            string    `json:"failed_step"`
	ErrorCode             string    `json:"error_code"`
	Attempts              int       `json:"attempt_count"`
	OccurredAt            time.Time `json:"occurred_at"`
}

type ModulePurgeService struct {
	repo        ModulePurgeRepository
	resolver    ModuleTenantAppResolver
	port        ModulePurgeDispatchPort
	now         func() time.Time
	lease       time.Duration
	maxAttempts int
}

type ModulePurgeOption func(*ModulePurgeService)

func WithModulePurgeClock(now func() time.Time) ModulePurgeOption {
	return func(s *ModulePurgeService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithModulePurgeDispatchPort(port ModulePurgeDispatchPort) ModulePurgeOption {
	return func(s *ModulePurgeService) { s.port = port }
}

func WithModulePurgeLease(lease time.Duration) ModulePurgeOption {
	return func(s *ModulePurgeService) {
		if lease > 0 {
			s.lease = lease
		}
	}
}

func WithModulePurgeMaxAttempts(max int) ModulePurgeOption {
	return func(s *ModulePurgeService) {
		if max > 0 {
			s.maxAttempts = max
		}
	}
}

func NewModulePurgeService(st *store.Store, opts ...ModulePurgeOption) (*ModulePurgeService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	repo := store.NewModulePurgeRepo(st)
	resolver := store.NewModuleEntitlementRepo(st)
	if repo == nil || resolver == nil {
		return nil, errors.New("ceremony: module purge repository is unavailable")
	}
	return NewModulePurgeServiceWithRepo(repo, resolver, opts...)
}

func NewModulePurgeServiceWithRepo(repo ModulePurgeRepository, resolver ModuleTenantAppResolver, opts ...ModulePurgeOption) (*ModulePurgeService, error) {
	if repo == nil {
		return nil, errors.New("ceremony: module purge repository is required")
	}
	svc := &ModulePurgeService{
		repo: repo, resolver: resolver,
		now:         func() time.Time { return time.Now().UTC() },
		lease:       30 * time.Second,
		maxAttempts: 5,
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func mapModulePurgeError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, store.ErrModuleTenantNotFound), errors.Is(err, store.ErrModuleAppNotFound):
		return fmt.Errorf("%w: %v", ErrModulePurgeInvalidRequest, err)
	case errors.Is(err, store.ErrModuleTenantAppMismatch):
		return fmt.Errorf("%w: %v", ErrModulePurgeForbidden, err)
	case errors.Is(err, store.ErrModulePurgeJobNotFound):
		return fmt.Errorf("%w: %v", ErrModulePurgeNotFound, err)
	case errors.Is(err, store.ErrModulePurgeJobConflict), errors.Is(err, store.ErrModulePurgeLeaseInactive),
		errors.Is(err, store.ErrModulePurgeNotAwaitingTerm):
		return fmt.Errorf("%w: %v", ErrModulePurgeConflict, err)
	case errors.Is(err, store.ErrModuleValidation), errors.Is(err, store.ErrModulePurgeInvalidEvidence),
		errors.Is(err, store.ErrModulePurgeInvalidEventRecord):
		return fmt.Errorf("%w: %v", ErrModulePurgeInvalidRequest, err)
	default:
		return err
	}
}

// ResolveTenantApp resolves the tenant's owning App and checks the token
// App claim when present.
func (s *ModulePurgeService) ResolveTenantApp(ctx context.Context, tenantID, claimAppID string) (string, error) {
	if s == nil || s.resolver == nil {
		return "", errors.New("ceremony: module purge tenant resolver is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return "", ErrModulePurgeInvalidRequest
	}
	appID, err := s.resolver.ResolveTenantAppID(ctx, tenantID)
	if err != nil {
		return "", mapModulePurgeError(err)
	}
	claimAppID = strings.TrimSpace(claimAppID)
	if claimAppID != "" && claimAppID != appID {
		return "", ErrModulePurgeForbidden
	}
	return appID, nil
}

func (s *ModulePurgeService) CreateJob(ctx context.Context, tenantID, claimAppID, moduleKey, actorID, reason string, dueAt time.Time) (store.ModulePurgeJob, error) {
	appID, err := s.ResolveTenantApp(ctx, tenantID, claimAppID)
	if err != nil {
		return store.ModulePurgeJob{}, err
	}
	moduleKey = strings.ToLower(strings.TrimSpace(moduleKey))
	if moduleKey == "" || moduleKey == "auth" {
		return store.ModulePurgeJob{}, ErrModulePurgeInvalidRequest
	}
	job, err := s.repo.CreateModulePurgeJob(ctx, strings.TrimSpace(tenantID), appID, moduleKey,
		strings.TrimSpace(actorID), strings.TrimSpace(reason), dueAt, s.now())
	if err != nil {
		return store.ModulePurgeJob{}, mapModulePurgeError(err)
	}
	return job, nil
}

func (s *ModulePurgeService) ListJobs(ctx context.Context, tenantID string) ([]store.ModulePurgeJob, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, ErrModulePurgeInvalidRequest
	}
	jobs, err := s.repo.ListModulePurgeJobs(ctx, tenantID)
	if err != nil {
		return nil, mapModulePurgeError(err)
	}
	if jobs == nil {
		jobs = []store.ModulePurgeJob{}
	}
	return jobs, nil
}

func (s *ModulePurgeService) GetJob(ctx context.Context, tenantID, jobID string) (store.ModulePurgeJob, error) {
	tenantID = strings.TrimSpace(tenantID)
	jobID = strings.TrimSpace(jobID)
	if tenantID == "" || jobID == "" {
		return store.ModulePurgeJob{}, ErrModulePurgeInvalidRequest
	}
	job, err := s.repo.GetModulePurgeJob(ctx, tenantID, jobID)
	if err != nil {
		return store.ModulePurgeJob{}, mapModulePurgeError(err)
	}
	return job, nil
}

func (s *ModulePurgeService) CancelJob(ctx context.Context, tenantID, jobID, actorID, reason string) (store.ModulePurgeJob, error) {
	tenantID = strings.TrimSpace(tenantID)
	jobID = strings.TrimSpace(jobID)
	if tenantID == "" || jobID == "" {
		return store.ModulePurgeJob{}, ErrModulePurgeInvalidRequest
	}
	job, err := s.repo.CancelModulePurgeJob(ctx, tenantID, jobID, strings.TrimSpace(actorID), strings.TrimSpace(reason), s.now())
	if err != nil {
		return store.ModulePurgeJob{}, mapModulePurgeError(err)
	}
	return job, nil
}

func (s *ModulePurgeService) RetryJob(ctx context.Context, tenantID, jobID, actorID, reason string) (store.ModulePurgeJob, error) {
	tenantID = strings.TrimSpace(tenantID)
	jobID = strings.TrimSpace(jobID)
	if tenantID == "" || jobID == "" {
		return store.ModulePurgeJob{}, ErrModulePurgeInvalidRequest
	}
	job, err := s.repo.RetryModulePurgeJob(ctx, tenantID, jobID, strings.TrimSpace(actorID), strings.TrimSpace(reason), s.now())
	if err != nil {
		return store.ModulePurgeJob{}, mapModulePurgeError(err)
	}
	return job, nil
}

func (s *ModulePurgeService) RecordTerminal(ctx context.Context, evidence store.ModulePurgeTerminalEvidence) (store.ModulePurgeTerminalRecord, error) {
	if s == nil || s.repo == nil {
		return store.ModulePurgeTerminalRecord{}, errors.New("ceremony: module purge service is not configured")
	}
	record, err := s.repo.RecordModulePurgeTerminalEvidence(ctx, evidence, s.now())
	if err != nil {
		return store.ModulePurgeTerminalRecord{}, mapModulePurgeError(err)
	}
	return record, nil
}

// RecordTerminalForTenant records terminal evidence for a job owned by the
// token-context tenant, deriving App/module/attempt/generation from the
// persisted job row rather than trusting payload authority fields.
func (s *ModulePurgeService) RecordTerminalForTenant(ctx context.Context, tenantID string, input ModulePurgeTerminalInput) (store.ModulePurgeTerminalRecord, error) {
	job, err := s.GetJob(ctx, tenantID, input.JobID)
	if err != nil {
		return store.ModulePurgeTerminalRecord{}, err
	}
	if job.AttemptID == "" {
		return store.ModulePurgeTerminalRecord{}, fmt.Errorf("%w: job has no active attempt", ErrModulePurgeInvalidRequest)
	}
	if strings.TrimSpace(input.AttemptID) != "" && strings.TrimSpace(input.AttemptID) != job.AttemptID {
		return store.ModulePurgeTerminalRecord{}, fmt.Errorf("%w: attempt_id does not match active job attempt", ErrModulePurgeInvalidRequest)
	}
	evidence := store.ModulePurgeTerminalEvidence{
		EventID: strings.TrimSpace(input.EventID), JobID: job.ID, AttemptID: job.AttemptID,
		Generation: job.Generation, EventType: strings.TrimSpace(input.EventType),
		Outcome: strings.TrimSpace(input.Outcome), TenantID: job.TenantID, AppID: job.AppID,
		ModuleKey: job.ModuleKey, SourceModule: strings.TrimSpace(input.SourceModule),
		ManifestVersion: strings.TrimSpace(input.ManifestVersion), ManifestHash: strings.TrimSpace(input.ManifestHash),
		ResultDigest: strings.TrimSpace(input.ResultDigest), DeletedRows: input.DeletedRows,
		AnonymizedRows: input.AnonymizedRows, RetainedRows: input.RetainedRows,
		RetentionEvidenceRefs: append([]string(nil), input.RetentionEvidenceRefs...),
		FailedStep:            strings.TrimSpace(input.FailedStep), ErrorCode: strings.TrimSpace(input.ErrorCode),
		Attempts: input.Attempts, OccurredAt: input.OccurredAt,
	}
	return s.RecordTerminal(ctx, evidence)
}

func (s *ModulePurgeService) RecordInboxEvent(ctx context.Context, eventID, jobID, eventType string) (bool, error) {
	if s == nil || s.repo == nil {
		return false, errors.New("ceremony: module purge service is not configured")
	}
	replay, err := s.repo.RecordModulePurgeInboxEvent(ctx, eventID, jobID, eventType, s.now())
	if err != nil {
		return false, mapModulePurgeError(err)
	}
	return replay, nil
}

func (s *ModulePurgeService) ListTerminalEvidence(ctx context.Context, tenantID, jobID string) ([]store.ModulePurgeTerminalEvidence, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, ErrModulePurgeInvalidRequest
	}
	items, err := s.repo.ListModulePurgeTerminalEvidence(ctx, tenantID, strings.TrimSpace(jobID))
	if err != nil {
		return nil, mapModulePurgeError(err)
	}
	if items == nil {
		items = []store.ModulePurgeTerminalEvidence{}
	}
	return items, nil
}

func (s *ModulePurgeService) ListInboxEvents(ctx context.Context, tenantID, jobID string) ([]store.ModulePurgeEventInbox, error) {
	if _, err := s.GetJob(ctx, tenantID, jobID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListModulePurgeInboxEventsForJob(ctx, strings.TrimSpace(jobID))
	if err != nil {
		return nil, mapModulePurgeError(err)
	}
	if items == nil {
		items = []store.ModulePurgeEventInbox{}
	}
	return items, nil
}

// DispatchOnce claims one due job, publishes a purge_requested event through
// the dispatch port (or completes purge_mode=none locally), and records the
// outcome. It never writes outside the auth schema.
func (s *ModulePurgeService) DispatchOnce(ctx context.Context) error {
	if s == nil || s.repo == nil {
		return errors.New("ceremony: module purge service is not configured")
	}
	now := s.now()
	job, found, err := s.repo.ClaimDueModulePurgeJob(ctx, now, s.lease)
	if err != nil {
		return mapModulePurgeError(err)
	}
	if !found {
		return nil
	}
	if job.PurgeMode == "none" {
		if err := s.repo.MarkModulePurgeCompletedLocal(ctx, job.ID+":completed", job.ID, job.TenantID, job.AppID, job.ModuleKey, now); err != nil {
			return mapModulePurgeError(err)
		}
		return nil
	}
	if s.port == nil {
		cause := ErrModulePurgePortMissing
		if markErr := s.repo.MarkModulePurgePublishFailed(ctx, job, cause, s.maxAttempts, now); markErr != nil {
			return fmt.Errorf("publish module purge: %v; record failure: %w", cause, markErr)
		}
		return nil
	}
	eventID, err := newV7(now)
	if err != nil {
		if markErr := s.repo.MarkModulePurgePublishFailed(ctx, job, err, s.maxAttempts, now); markErr != nil {
			return fmt.Errorf("mint module purge event id: %v; record failure: %w", err, markErr)
		}
		return nil
	}
	event := ModulePurgeDispatchEvent{
		EventID: eventID, EventType: "auth.module_data.purge_requested",
		JobID: job.ID, AttemptID: job.AttemptID, Generation: job.Generation,
		TenantID: job.TenantID, AppID: job.AppID, ModuleKey: job.ModuleKey,
		DueAt: job.DueAt, OccurredAt: now,
	}
	if err := s.port.PublishModulePurgeRequested(ctx, event); err != nil {
		if markErr := s.repo.MarkModulePurgePublishFailed(ctx, job, err, s.maxAttempts, now); markErr != nil {
			return fmt.Errorf("publish module purge: %v; record failure: %w", err, markErr)
		}
		return nil
	}
	if err := s.repo.MarkModulePurgeDispatched(ctx, job.ID, now); err != nil {
		return mapModulePurgeError(err)
	}
	return nil
}
