package partnerworker

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

// Worker config defaults.
const (
	defaultActorID = "partner-onboarding-worker"
)

// Ports bundles the participant adapters the worker invokes directly. The
// control-plane provisioner is consumed through PartnerOnboardingService; it
// is also accepted here so NewWorker can construct the service when needed.
type Ports struct {
	Billing      ceremony.PartnerBillingParticipant
	Site         ceremony.PartnerSiteParticipant
	ControlPlane ceremony.PartnerControlPlaneProvisioner
}

// Deps are the explicit dependencies passed to NewWorker. Service may be nil
// (NewWorker builds it from pool + Ports + AuditHook) or supplied by the
// caller. AuditHook is wired into the constructed service; when Service is
// supplied it must already own its audit hook. DomainProbe is optional and
// enables erp_domain_ready polling.
type Deps struct {
	Service        *ceremony.PartnerOnboardingService
	Ports          Ports
	AuditHook      ceremony.PartnerLifecycleAuditHook
	DomainProbe    ERPDomainProbe
	Now            func() time.Time
	PlatformSuffix string
}

// WorkerConfig configures polling, leases, attempts and retry backoff.
type WorkerConfig struct {
	OwnerID        string
	ActorID        string
	PollInterval   time.Duration
	BatchSize      int
	LeaseDuration  time.Duration
	AttemptTimeout time.Duration
	MaxAttempts    int
	RetryBaseDelay time.Duration
	RetryMaxDelay  time.Duration
	ErrorBackoff   time.Duration
	PlatformSuffix string
	Now            func() time.Time
}

// WorkerResult summarizes one RunOnce invocation.
type WorkerResult struct {
	Claimed   int `json:"claimed"`
	Completed int `json:"completed"`
	Advanced  int `json:"advanced"`
	Waiting   int `json:"waiting"`
	Retried   int `json:"retried"`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped"`
	LeaseLost int `json:"lease_lost"`
}

// Worker polls and drives approved partner onboarding runs.
type Worker struct {
	store       *store.Store
	svc         *ceremony.PartnerOnboardingService
	ports       Ports
	audit       ceremony.PartnerLifecycleAuditHook
	domainProbe ERPDomainProbe
	cfg         WorkerConfig
}

// NewWorker validates dependencies and builds a lease-owning worker. It never
// performs network calls.
func NewWorker(pool *pgxpool.Pool, deps Deps, cfg WorkerConfig) (*Worker, error) {
	if pool == nil {
		return nil, errors.New("partnerworker: pool is required")
	}
	now := cfg.Now
	if now == nil {
		now = deps.Now
	}
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	// Normalize the config clock to the resolved clock.
	cfg.Now = now
	normalized, err := normalizeWorkerConfig(cfg)
	if err != nil {
		return nil, err
	}
	st := store.New(pool)
	svc := deps.Service
	if svc == nil {
		opts := []ceremony.PartnerOnboardingOption{
			ceremony.WithPartnerOnboardingClock(now),
		}
		if deps.AuditHook != nil {
			opts = append(opts, ceremony.WithPartnerOnboardingAuditHook(deps.AuditHook))
		}
		if deps.Ports.Billing != nil {
			opts = append(opts, ceremony.WithPartnerOnboardingBilling(deps.Ports.Billing))
		}
		if deps.Ports.Site != nil {
			opts = append(opts, ceremony.WithPartnerOnboardingSite(deps.Ports.Site))
		}
		if deps.Ports.ControlPlane != nil {
			opts = append(opts, ceremony.WithPartnerOnboardingControlPlane(deps.Ports.ControlPlane))
		}
		built, buildErr := ceremony.NewPartnerOnboardingService(st, opts...)
		if buildErr != nil {
			return nil, buildErr
		}
		svc = built
	}
	if svc == nil {
		return nil, errors.New("partnerworker: onboarding service is required")
	}
	suffix := strings.TrimSpace(deps.PlatformSuffix)
	if suffix == "" {
		suffix = envPlatformSuffix()
	}
	return &Worker{
		store: st, svc: svc, ports: deps.Ports, audit: deps.AuditHook,
		domainProbe: deps.DomainProbe, cfg: normalized,
	}, nil
}

func normalizeWorkerConfig(cfg WorkerConfig) (WorkerConfig, error) {
	if cfg.PollInterval < 0 || cfg.LeaseDuration < 0 || cfg.AttemptTimeout < 0 ||
		cfg.RetryBaseDelay < 0 || cfg.RetryMaxDelay < 0 || cfg.ErrorBackoff < 0 || cfg.BatchSize < 0 || cfg.MaxAttempts < 0 {
		return WorkerConfig{}, errors.New("partnerworker: worker configuration values must not be negative")
	}
	if cfg.PollInterval == 0 {
		cfg.PollInterval = DefaultPollInterval
	}
	if cfg.BatchSize == 0 {
		cfg.BatchSize = DefaultBatchSize
	}
	if cfg.LeaseDuration == 0 {
		cfg.LeaseDuration = DefaultLeaseDuration
	}
	if cfg.AttemptTimeout == 0 {
		cfg.AttemptTimeout = minDuration(DefaultAttemptTimeout, cfg.LeaseDuration)
	}
	if cfg.AttemptTimeout > cfg.LeaseDuration {
		// An attempt must end before its lease can be stolen. Clamp rather
		// than overrun the lease.
		cfg.AttemptTimeout = cfg.LeaseDuration
	}
	if cfg.MaxAttempts == 0 {
		cfg.MaxAttempts = DefaultMaxAttempts
	}
	if cfg.RetryBaseDelay == 0 {
		cfg.RetryBaseDelay = DefaultRetryBaseDelay
	}
	if cfg.RetryMaxDelay == 0 {
		cfg.RetryMaxDelay = DefaultRetryMaxDelay
	}
	if cfg.RetryMaxDelay < cfg.RetryBaseDelay {
		return WorkerConfig{}, errors.New("partnerworker: retry max delay must not be less than base delay")
	}
	if cfg.ErrorBackoff == 0 {
		cfg.ErrorBackoff = cfg.PollInterval
	}
	cfg.OwnerID = strings.TrimSpace(cfg.OwnerID)
	if cfg.OwnerID == "" {
		cfg.OwnerID = defaultOwnerID()
	}
	cfg.ActorID = strings.TrimSpace(cfg.ActorID)
	if cfg.ActorID == "" {
		cfg.ActorID = defaultActorID
	}
	if cfg.Now == nil {
		cfg.Now = func() time.Time { return time.Now().UTC() }
	}
	return cfg, nil
}

func defaultOwnerID() string {
	host, _ := os.Hostname()
	if strings.TrimSpace(host) == "" {
		host = "worker"
	}
	var suffix [4]byte
	_, _ = rand.Read(suffix[:])
	return fmt.Sprintf("partner-worker:%s:%d:%s", host, os.Getpid(), hex.EncodeToString(suffix[:]))
}

// Config returns the normalized worker configuration.
func (w *Worker) Config() WorkerConfig {
	if w == nil {
		return WorkerConfig{}
	}
	return w.cfg
}

func (w *Worker) now() time.Time {
	if w == nil || w.cfg.Now == nil {
		return time.Now().UTC()
	}
	return w.cfg.Now().UTC()
}

func (w *Worker) suffix() string {
	if w != nil && strings.TrimSpace(w.cfg.PlatformSuffix) != "" {
		return strings.TrimSpace(w.cfg.PlatformSuffix)
	}
	return envPlatformSuffix()
}

// envPlatformSuffix accepts the canonical worker-prefixed env key and the
// historical shorter alias.
func envPlatformSuffix() string {
	for _, key := range []string{"AUTH_PARTNER_WORKER_PLATFORM_SUFFIX", "AUTH_PARTNER_PLATFORM_SUFFIX"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

// RunOnce claims up to limit due runs, executes at most one bounded attempt
// per claimed run, and returns a summary. Concurrent workers are serialized
// by row locks plus fenced leases; a worker that loses its lease never
// overwrites the new owner's state.
func (w *Worker) RunOnce(ctx context.Context, limit int) (WorkerResult, error) {
	var result WorkerResult
	if w == nil || w.store == nil || w.svc == nil {
		return result, errors.New("partnerworker: worker is not configured")
	}
	if limit <= 0 {
		limit = 1
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	claims, err := w.claimRuns(ctx, w.now(), limit)
	if err != nil {
		return result, err
	}
	result.Claimed = len(claims)
	var firstErr error
	for index, claim := range claims {
		if err := ctx.Err(); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			// Release remaining claims so another worker can pick them up
			// immediately after a graceful stop.
			for _, remaining := range claims[index:] {
				_, _ = w.releaseFromAnyContext(ctx, remaining.run.ID, remaining.token, remaining.state)
			}
			break
		}
		outcome, processErr := w.processClaim(ctx, claim)
		if processErr != nil {
			if errors.Is(processErr, errLeaseLost) {
				result.LeaseLost++
				continue
			}
			if ctx.Err() != nil {
				if firstErr == nil {
					firstErr = ctx.Err()
				}
				break
			}
			if firstErr == nil {
				firstErr = processErr
			}
			continue
		}
		switch outcome {
		case outcomeCompleted:
			result.Completed++
		case outcomeAdvanced:
			result.Advanced++
		case outcomeWaiting:
			result.Waiting++
		case outcomeRetried:
			result.Retried++
		case outcomeFailed:
			result.Failed++
		case outcomeSkipped:
			result.Skipped++
		case outcomeLeaseLost:
			result.LeaseLost++
		}
	}
	return result, firstErr
}

// Run polls until ctx is cancelled. Empty polls sleep PollInterval; worker
// errors log and sleep with capped exponential error backoff. Cancellation
// stops the loop gracefully with nil after releasing the in-flight attempt.
func (w *Worker) Run(ctx context.Context) error {
	if w == nil || w.store == nil || w.svc == nil {
		return errors.New("partnerworker: worker is not configured")
	}
	errorBackoff := w.cfg.ErrorBackoff
	maxBackoff := 30 * time.Second
	if errorBackoff > maxBackoff {
		maxBackoff = errorBackoff
	}
	for {
		if ctx.Err() != nil {
			return nil
		}
		result, err := w.RunOnce(ctx, w.cfg.BatchSize)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("partner onboarding worker %s: %v", w.cfg.OwnerID, err)
			if !sleepContext(ctx, errorBackoff) {
				return nil
			}
			errorBackoff *= 2
			if errorBackoff > maxBackoff {
				errorBackoff = maxBackoff
			}
			continue
		}
		errorBackoff = w.cfg.ErrorBackoff
		if result.Claimed > 0 {
			continue
		}
		if !sleepContext(ctx, w.cfg.PollInterval) {
			return nil
		}
	}
}

func sleepContext(ctx context.Context, delay time.Duration) bool {
	if delay <= 0 {
		delay = time.Millisecond
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

type workerOutcome string

const (
	outcomeSkipped   workerOutcome = "skipped"
	outcomeWaiting   workerOutcome = "waiting"
	outcomeAdvanced  workerOutcome = "advanced"
	outcomeCompleted workerOutcome = "completed"
	outcomeRetried   workerOutcome = "retried"
	outcomeFailed    workerOutcome = "failed"
	outcomeLeaseLost workerOutcome = "lease_lost"
)

func (w *Worker) processClaim(ctx context.Context, claim claimedRun) (workerOutcome, error) {
	state := claim.state
	id := claim.run.ID
	token := claim.token
	attemptCtx, cancel := context.WithTimeout(ctx, w.cfg.AttemptTimeout)
	defer cancel()

	run, err := w.loadRun(ctx, id)
	if err != nil {
		if errors.Is(err, ceremony.ErrPartnerOnboardingNotFound) {
			_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
			if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
				return outcomeSkipped, releaseErr
			}
			return outcomeSkipped, nil
		}
		_, _ = w.releaseFromAnyContext(ctx, id, token, state)
		return outcomeSkipped, err
	}
	switch run.Status {
	case "cancelled", "rejected", "draft", "pending_approval":
		if _, releaseErr := w.releaseFromAnyContext(ctx, id, token, state); releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
			return outcomeSkipped, releaseErr
		}
		return outcomeSkipped, nil
	case "completed":
		state.Attempts = 0
		state.Retryable = false
		state.Terminal = false
		state.NextAttemptAt = nil
		_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
		if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
			return outcomeCompleted, releaseErr
		}
		return outcomeCompleted, nil
	}

	if run.Status == "failed" {
		if state.Terminal || !state.Retryable || state.Attempts >= w.cfg.MaxAttempts {
			_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
			if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
				return outcomeSkipped, releaseErr
			}
			return outcomeSkipped, nil
		}
		if state.NextAttemptAt != nil && state.NextAttemptAt.After(w.now()) {
			_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
			if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
				return outcomeSkipped, releaseErr
			}
			return outcomeSkipped, nil
		}
		if err := w.ensureLease(ctx, id, token); err != nil {
			if errors.Is(err, errLeaseLost) {
				return outcomeLeaseLost, nil
			}
			return outcomeSkipped, err
		}
		retriedRun, retryErr := w.svc.Retry(ctx, id, w.cfg.ActorID, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: run.Version})
		if retryErr != nil {
			if errors.Is(retryErr, ceremony.ErrPartnerOnboardingNotFound) {
				_, _ = w.releaseFromAnyContext(ctx, id, token, state)
				return outcomeSkipped, nil
			}
			return w.handleActionError(ctx, id, token, state, retryErr)
		}
		run = retriedRun
		state.LastAction = "retry"
	}

	if run.Status == "provisioning" || run.Status == "waiting_readiness" {
		if state.Terminal {
			// An operator retry moved a terminal failure back into an active
			// state; start a fresh attempt budget while preserving lease.
			state.Terminal = false
			state.Retryable = false
			state.Attempts = 0
			state.NextAttemptAt = nil
			state.LastError = ""
			state.LastErrorCode = ""
			state.LastErrorAt = nil
			state.TerminalVersion = 0
			ok, persistErr := w.persistLeasedState(ctx, id, token, state, w.now())
			if persistErr != nil {
				return outcomeSkipped, persistErr
			}
			if !ok {
				return outcomeLeaseLost, nil
			}
		}
	}

	actionsPerformed := 0
	for {
		if err := ctx.Err(); err != nil {
			_, _ = w.releaseFromAnyContext(ctx, id, token, state)
			return outcomeSkipped, err
		}
		if err := attemptCtx.Err(); err != nil {
			// Attempt timeout elapsed; record as a retryable timeout failure
			// using the parent context for bookkeeping.
			return w.handleActionError(ctx, id, token, state, context.DeadlineExceeded)
		}
		current, loadErr := w.loadRun(ctx, id)
		if loadErr != nil {
			if errors.Is(loadErr, ceremony.ErrPartnerOnboardingNotFound) {
				_, _ = w.releaseFromAnyContext(ctx, id, token, state)
				return outcomeSkipped, nil
			}
			return w.handleActionError(ctx, id, token, state, loadErr)
		}
		run = current
		if run.Status == "cancelled" || run.Status == "rejected" || run.Status == "draft" || run.Status == "pending_approval" {
			_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
			if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
				return outcomeSkipped, releaseErr
			}
			return outcomeSkipped, nil
		}
		if run.Status == "completed" {
			state.Attempts = 0
			state.Retryable = false
			state.Terminal = false
			state.NextAttemptAt = nil
			_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
			if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
				return outcomeCompleted, releaseErr
			}
			return outcomeCompleted, nil
		}
		if run.Status != "provisioning" && run.Status != "waiting_readiness" {
			_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
			if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
				return outcomeSkipped, releaseErr
			}
			return outcomeSkipped, nil
		}
		if err := attemptCtx.Err(); err != nil {
			return w.handleActionError(ctx, id, token, state, context.DeadlineExceeded)
		}
		updated, acted, actionErr := w.nextAction(attemptCtx, run, token)
		if actionErr != nil {
			if errors.Is(actionErr, errLeaseLost) {
				return outcomeLeaseLost, nil
			}
			if ctx.Err() != nil {
				_, _ = w.releaseFromAnyContext(ctx, id, token, state)
				return outcomeSkipped, ctx.Err()
			}
			return w.handleActionError(ctx, id, token, state, actionErr)
		}
		if !acted {
			// No actionable work currently (waiting for external evidence or
			// a participant port unavailable): clear transient attempt state
			// and release the lease for the next poll.
			state.Attempts = 0
			state.Retryable = false
			state.Terminal = false
			state.NextAttemptAt = nil
			state.LastError = ""
			state.LastErrorCode = ""
			state.LastErrorAt = nil
			_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
			if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
				return outcomeWaiting, releaseErr
			}
			if releaseErr != nil {
				return outcomeLeaseLost, nil
			}
			if actionsPerformed > 0 {
				return outcomeAdvanced, nil
			}
			return outcomeWaiting, nil
		}
		actionsPerformed++
		state.Attempts = 0
		state.Retryable = false
		state.Terminal = false
		state.NextAttemptAt = nil
		state.LastError = ""
		state.LastErrorCode = ""
		state.LastErrorAt = nil
		state.TerminalVersion = 0
		if updated != nil {
			run = updated
		}
		ok, persistErr := w.persistLeasedState(ctx, id, token, state, w.now())
		if persistErr != nil {
			return outcomeSkipped, persistErr
		}
		if !ok {
			return outcomeLeaseLost, nil
		}
		if updated != nil && updated.Status == "completed" {
			_, releaseErr := w.releaseFromAnyContext(ctx, id, token, state)
			if releaseErr != nil && !errors.Is(releaseErr, errLeaseLost) {
				return outcomeCompleted, releaseErr
			}
			return outcomeCompleted, nil
		}
	}
}

// nextAction runs the next gated orchestration action for run. It returns
// acted=false when no action is currently executable.
func (w *Worker) nextAction(ctx context.Context, run *ceremony.PartnerOnboardingRun, token string) (*ceremony.PartnerOnboardingRun, bool, error) {
	steps := []func(context.Context, *ceremony.PartnerOnboardingRun, string) (bool, *ceremony.PartnerOnboardingRun, error){
		w.actionControlPlane,
		w.actionBilling,
		w.actionAdminAcceptance,
		w.actionSite,
		w.actionERPDomain,
	}
	for _, step := range steps {
		acted, updated, err := step(ctx, run, token)
		if err != nil {
			return updated, acted, err
		}
		if acted {
			return updated, true, nil
		}
	}
	return run, false, nil
}

func (w *Worker) retryDelay(attempt int) time.Duration {
	base := w.cfg.RetryBaseDelay
	if base <= 0 {
		base = DefaultRetryBaseDelay
	}
	if attempt < 1 {
		attempt = 1
	}
	shift := attempt - 1
	if shift > 20 {
		shift = 20
	}
	delay := base * time.Duration(1<<uint(shift))
	if max := w.cfg.RetryMaxDelay; max > 0 && delay > max {
		delay = max
	}
	if delay <= 0 {
		delay = time.Second
	}
	return delay
}

func (w *Worker) releaseFromAnyContext(ctx context.Context, id, token string, state workerState) (bool, error) {
	base := context.Background()
	if ctx != nil {
		base = context.WithoutCancel(ctx)
	}
	releaseCtx, cancel := context.WithTimeout(base, 5*time.Second)
	defer cancel()
	ok, err := w.releaseLease(releaseCtx, id, token, state, w.now())
	if err != nil {
		return false, err
	}
	if !ok {
		return false, errLeaseLost
	}
	return true, nil
}

func (w *Worker) handleActionError(parentCtx context.Context, id, token string, state workerState, actionErr error) (workerOutcome, error) {
	cls := classifyError(actionErr)
	if errors.Is(actionErr, errLeaseLost) {
		return outcomeLeaseLost, nil
	}
	if cls.canceled {
		if _, err := w.releaseFromAnyContext(parentCtx, id, token, state); err != nil && !errors.Is(err, errLeaseLost) {
			return outcomeSkipped, err
		}
		return outcomeSkipped, nil
	}
	if cls.stale {
		if _, err := w.releaseFromAnyContext(parentCtx, id, token, state); err != nil && !errors.Is(err, errLeaseLost) {
			return outcomeSkipped, err
		}
		return outcomeSkipped, nil
	}
	if cls.portUnavail {
		if _, err := w.releaseFromAnyContext(parentCtx, id, token, state); err != nil && !errors.Is(err, errLeaseLost) {
			return outcomeWaiting, err
		}
		return outcomeWaiting, nil
	}
	now := w.now().UTC()
	state.Attempts++
	state.LastError = truncateMessage(actionErr.Error(), 512)
	state.LastErrorCode = formatErrorCode(cls.code)
	state.LastErrorAt = &now

	fresh, loadErr := w.loadRun(parentCtx, id)
	if loadErr != nil {
		if errors.Is(loadErr, ceremony.ErrPartnerOnboardingNotFound) {
			_, _ = w.releaseFromAnyContext(parentCtx, id, token, state)
			return outcomeSkipped, nil
		}
		_, _ = w.releaseFromAnyContext(parentCtx, id, token, state)
		return outcomeSkipped, loadErr
	}
	terminal := cls.terminal || !cls.retryable || state.Attempts >= w.cfg.MaxAttempts
	if terminal {
		state.Terminal = true
		state.Retryable = false
		state.NextAttemptAt = nil
		state.TerminalVersion = fresh.Version
		if fresh.Status == "provisioning" || fresh.Status == "waiting_readiness" {
			code := "partner_worker_terminal_failure"
			if !cls.terminal && state.Attempts >= w.cfg.MaxAttempts {
				code = "partner_worker_retry_exhausted"
			}
			failedRun, failErr := w.svc.FailProvisioning(parentCtx, id, w.cfg.ActorID, fresh.Version, code, truncateMessage(actionErr.Error(), 512))
			if failErr != nil {
				failClass := classifyError(failErr)
				if failClass.stale || failClass.canceled || failClass.portUnavail {
					// The run changed or was cancelled/completed externally;
					// do not clobber it, just release our lease.
					state.Terminal = false
					state.Retryable = false
					state.NextAttemptAt = nil
					_, _ = w.releaseFromAnyContext(parentCtx, id, token, state)
					return outcomeSkipped, nil
				}
				_, _ = w.releaseFromAnyContext(parentCtx, id, token, state)
				return outcomeFailed, failErr
			}
			if failedRun != nil {
				state.TerminalVersion = failedRun.Version
			}
		}
		if _, err := w.releaseFromAnyContext(parentCtx, id, token, state); err != nil && !errors.Is(err, errLeaseLost) {
			return outcomeFailed, err
		}
		return outcomeFailed, nil
	}
	state.Retryable = true
	state.Terminal = false
	next := now.Add(w.retryDelay(state.Attempts))
	state.NextAttemptAt = &next
	if _, err := w.releaseFromAnyContext(parentCtx, id, token, state); err != nil && !errors.Is(err, errLeaseLost) {
		return outcomeRetried, err
	}
	return outcomeRetried, nil
}
