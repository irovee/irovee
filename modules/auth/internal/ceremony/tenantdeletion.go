package ceremony

// Tenant deletion ceremony: request with exact tenant-name confirmation,
// cancel/restore before purge starts, retry failed purges, and execute a
// due fully-acknowledged request through a port so no cross-schema
// destructive action happens inside Auth.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrTenantDeletionInvalidRequest = errors.New("ceremony: tenant deletion request is invalid")
	ErrTenantDeletionForbidden      = errors.New("ceremony: tenant deletion context is forbidden")
	ErrTenantDeletionNotFound       = errors.New("ceremony: tenant deletion target was not found")
	ErrTenantDeletionNotReady       = errors.New("ceremony: tenant deletion is not ready to execute")
	ErrTenantDeletionConflict       = errors.New("ceremony: tenant deletion state transition conflicts")
	ErrTenantDeletionExecution      = errors.New("ceremony: tenant deletion execution failed")
)

type TenantDeletionExecution struct {
	RequestID   string
	TenantID    string
	AppID       string
	TargetKind  string
	RequestedBy string
	ConfirmedBy string
	Reason      string
	PurgeAfter  time.Time
}

// TenantDeletionExecutionPort performs any destructive external action for
// a due tenant deletion request. It is the only cross-schema extension
// point; default implementations must not touch other module schemas.
type TenantDeletionExecutionPort interface {
	ExecuteTenantDeletion(context.Context, TenantDeletionExecution) error
}

type LocalAuthTenantDeletionExecutor struct{}

func (LocalAuthTenantDeletionExecutor) ExecuteTenantDeletion(context.Context, TenantDeletionExecution) error {
	return nil
}

type TenantDeletionRepository interface {
	RequestTenantDeletion(context.Context, string, string, string, string, time.Time) (store.TenantDeletionRequest, error)
	GetTenantDeletion(context.Context, string) (store.TenantDeletionRequest, error)
	RestoreTenantDeletion(context.Context, string, string, string, time.Time) (store.TenantDeletionRequest, error)
	RetryTenantDeletion(context.Context, string, string, string, time.Time) (store.TenantDeletionRequest, error)
	ListReadyTenantDeletions(context.Context, time.Time) ([]store.TenantDeletionRequest, error)
	GetReadyTenantDeletion(context.Context, string, time.Time) (store.TenantDeletionRequest, error)
	MarkTenantDeletionFailed(context.Context, string, error, time.Time) error
	CompleteTenantDeletion(context.Context, string, time.Time) (store.TenantDeletionRequest, error)
}

type TenantDeletionService struct {
	repo     TenantDeletionRepository
	executor TenantDeletionExecutionPort
	now      func() time.Time
}

type TenantDeletionOption func(*TenantDeletionService)

func WithTenantDeletionClock(now func() time.Time) TenantDeletionOption {
	return func(s *TenantDeletionService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithTenantDeletionExecutor(executor TenantDeletionExecutionPort) TenantDeletionOption {
	return func(s *TenantDeletionService) {
		if executor != nil {
			s.executor = executor
		}
	}
}

func NewTenantDeletionService(st *store.Store, opts ...TenantDeletionOption) (*TenantDeletionService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	repo := store.NewTenantDeletionRepo(st)
	if repo == nil {
		return nil, errors.New("ceremony: tenant deletion repository is unavailable")
	}
	return NewTenantDeletionServiceWithRepo(repo, opts...)
}

func NewTenantDeletionServiceWithRepo(repo TenantDeletionRepository, opts ...TenantDeletionOption) (*TenantDeletionService, error) {
	if repo == nil {
		return nil, errors.New("ceremony: tenant deletion repository is required")
	}
	svc := &TenantDeletionService{
		repo: repo, executor: LocalAuthTenantDeletionExecutor{},
		now: func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func mapTenantDeletionError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, store.ErrTenantDeletionTenantNotFound):
		return fmt.Errorf("%w: %v", ErrTenantDeletionNotFound, err)
	case errors.Is(err, store.ErrTenantDeletionConfirmMismatch), errors.Is(err, store.ErrTenantDeletionValidation):
		return fmt.Errorf("%w: %v", ErrTenantDeletionInvalidRequest, err)
	case errors.Is(err, store.ErrTenantDeletionRestoreConflict), errors.Is(err, store.ErrTenantDeletionRetryConflict),
		errors.Is(err, store.ErrTenantDeletionConflict):
		return fmt.Errorf("%w: %v", ErrTenantDeletionConflict, err)
	case errors.Is(err, store.ErrTenantDeletionNotReady):
		return fmt.Errorf("%w: %v", ErrTenantDeletionNotReady, err)
	default:
		return err
	}
}

func (s *TenantDeletionService) Request(ctx context.Context, tenantID, actorID, reason, confirmName string) (store.TenantDeletionRequest, error) {
	if s == nil || s.repo == nil {
		return store.TenantDeletionRequest{}, errors.New("ceremony: tenant deletion service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	confirmName = strings.TrimSpace(confirmName)
	if tenantID == "" || confirmName == "" {
		return store.TenantDeletionRequest{}, ErrTenantDeletionInvalidRequest
	}
	req, err := s.repo.RequestTenantDeletion(ctx, tenantID, strings.TrimSpace(actorID), strings.TrimSpace(reason), confirmName, s.now())
	if err != nil {
		return store.TenantDeletionRequest{}, mapTenantDeletionError(err)
	}
	return req, nil
}

func (s *TenantDeletionService) Get(ctx context.Context, tenantID string) (store.TenantDeletionRequest, error) {
	if s == nil || s.repo == nil {
		return store.TenantDeletionRequest{}, errors.New("ceremony: tenant deletion service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return store.TenantDeletionRequest{}, ErrTenantDeletionInvalidRequest
	}
	req, err := s.repo.GetTenantDeletion(ctx, tenantID)
	if err != nil {
		return store.TenantDeletionRequest{}, mapTenantDeletionError(err)
	}
	return req, nil
}

func (s *TenantDeletionService) Restore(ctx context.Context, tenantID, actorID, reason string) (store.TenantDeletionRequest, error) {
	if s == nil || s.repo == nil {
		return store.TenantDeletionRequest{}, errors.New("ceremony: tenant deletion service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return store.TenantDeletionRequest{}, ErrTenantDeletionInvalidRequest
	}
	req, err := s.repo.RestoreTenantDeletion(ctx, tenantID, strings.TrimSpace(actorID), strings.TrimSpace(reason), s.now())
	if err != nil {
		return store.TenantDeletionRequest{}, mapTenantDeletionError(err)
	}
	return req, nil
}

func (s *TenantDeletionService) Cancel(ctx context.Context, tenantID, actorID, reason string) (store.TenantDeletionRequest, error) {
	return s.Restore(ctx, tenantID, actorID, reason)
}

func (s *TenantDeletionService) Retry(ctx context.Context, tenantID, actorID, reason string) (store.TenantDeletionRequest, error) {
	if s == nil || s.repo == nil {
		return store.TenantDeletionRequest{}, errors.New("ceremony: tenant deletion service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return store.TenantDeletionRequest{}, ErrTenantDeletionInvalidRequest
	}
	req, err := s.repo.RetryTenantDeletion(ctx, tenantID, strings.TrimSpace(actorID), strings.TrimSpace(reason), s.now())
	if err != nil {
		return store.TenantDeletionRequest{}, mapTenantDeletionError(err)
	}
	return req, nil
}

func (s *TenantDeletionService) executeRequest(ctx context.Context, req store.TenantDeletionRequest, actorID, reason string) (store.TenantDeletionRequest, error) {
	executor := s.executor
	if executor == nil {
		executor = LocalAuthTenantDeletionExecutor{}
	}
	execution := TenantDeletionExecution{
		RequestID: req.ID, TenantID: req.TenantID, AppID: req.AppID,
		TargetKind: req.TargetKind, RequestedBy: req.RequestedBy,
		ConfirmedBy: strings.TrimSpace(actorID), Reason: strings.TrimSpace(reason),
		PurgeAfter: req.PurgeAfter,
	}
	now := s.now()
	if err := executor.ExecuteTenantDeletion(ctx, execution); err != nil {
		if markErr := s.repo.MarkTenantDeletionFailed(ctx, req.ID, err, now); markErr != nil {
			return req, fmt.Errorf("%w: %v; record failure: %v", ErrTenantDeletionExecution, err, markErr)
		}
		return req, fmt.Errorf("%w: %v", ErrTenantDeletionExecution, err)
	}
	completed, err := s.repo.CompleteTenantDeletion(ctx, req.ID, now)
	if err != nil {
		return req, mapTenantDeletionError(err)
	}
	return completed, nil
}

// ExecuteTenantDeletion executes the current tenant's latest due, fully
// acknowledged deletion request through the execution port.
func (s *TenantDeletionService) ExecuteTenantDeletion(ctx context.Context, tenantID, actorID, reason string) (store.TenantDeletionRequest, error) {
	if s == nil || s.repo == nil {
		return store.TenantDeletionRequest{}, errors.New("ceremony: tenant deletion service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return store.TenantDeletionRequest{}, ErrTenantDeletionInvalidRequest
	}
	req, err := s.repo.GetReadyTenantDeletion(ctx, tenantID, s.now())
	if err != nil {
		return store.TenantDeletionRequest{}, mapTenantDeletionError(err)
	}
	return s.executeRequest(ctx, req, actorID, reason)
}

// ExecuteReadyTenantDeletions is the worker entrypoint that executes all due
// fully-acknowledged requests through the execution port.
func (s *TenantDeletionService) ExecuteReadyTenantDeletions(ctx context.Context) (int, error) {
	if s == nil || s.repo == nil {
		return 0, errors.New("ceremony: tenant deletion service is not configured")
	}
	ready, err := s.repo.ListReadyTenantDeletions(ctx, s.now())
	if err != nil {
		return 0, mapTenantDeletionError(err)
	}
	completed := 0
	for _, req := range ready {
		if _, err := s.executeRequest(ctx, req, "system", "scheduled tenant deletion execution"); err != nil {
			return completed, err
		}
		completed++
	}
	return completed, nil
}
