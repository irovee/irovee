package partnerworker

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

// workerStateKey is the namespaced readiness_json key storing worker lease,
// retry/backoff and terminal evidence. The lifecycle service preserves
// unknown readiness keys when recording gates, so no schema change is needed.
const workerStateKey = "partner_worker"

// workerState is the persisted worker coordination metadata.
type workerState struct {
	Owner           string     `json:"owner,omitempty"`
	Token           string     `json:"token,omitempty"`
	LeaseUntil      *time.Time `json:"lease_until,omitempty"`
	Attempts        int        `json:"attempts,omitempty"`
	NextAttemptAt   *time.Time `json:"next_attempt_at,omitempty"`
	Retryable       bool       `json:"retryable,omitempty"`
	Terminal        bool       `json:"terminal,omitempty"`
	TerminalVersion int        `json:"terminal_version,omitempty"`
	LastError       string     `json:"last_error,omitempty"`
	LastErrorCode   string     `json:"last_error_code,omitempty"`
	LastErrorAt     *time.Time `json:"last_error_at,omitempty"`
	LastAction      string     `json:"last_action,omitempty"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty"`
}

type claimedRun struct {
	run   *ceremony.PartnerOnboardingRun
	token string
	state workerState
}

const claimCandidatesSQL = `
SELECT id::text
FROM auth.partner_onboarding_runs
WHERE (
	(
		status IN ('provisioning', 'waiting_readiness')
		AND COALESCE(readiness_json->'workflow_approved'->>'ready', '') = 'true'
		AND COALESCE(readiness_json->'catalog_packages'->>'ready', '') = 'true'
	)
	OR (
		status = 'failed'
		AND COALESCE(readiness_json->'partner_worker'->>'retryable', 'false') = 'true'
		AND COALESCE(readiness_json->'partner_worker'->>'terminal', 'false') <> 'true'
		AND COALESCE(NULLIF(readiness_json->'partner_worker'->>'attempts', '')::int, 0) < $3
	)
)
AND COALESCE(NULLIF(readiness_json->'partner_worker'->>'lease_until', ''), '1970-01-01T00:00:00Z')::timestamptz <= $1
AND COALESCE(NULLIF(readiness_json->'partner_worker'->>'next_attempt_at', ''), '1970-01-01T00:00:00Z')::timestamptz <= $1
ORDER BY updated_at ASC, id ASC
LIMIT $2
FOR UPDATE SKIP LOCKED`

const setWorkerStateSQL = `UPDATE auth.partner_onboarding_runs
SET readiness_json = jsonb_set(COALESCE(readiness_json, '{}'::jsonb), '{partner_worker}', $2::jsonb, true)
WHERE id = $1::uuid`

const setLeasedWorkerStateSQL = setWorkerStateSQL + ` AND readiness_json->'partner_worker'->>'token' = $3`

func cloneReadiness(readiness map[string]any) map[string]any {
	out := make(map[string]any, len(readiness)+1)
	for key, value := range readiness {
		out[key] = value
	}
	return out
}

func parseWorkerState(readiness map[string]any) workerState {
	if readiness == nil {
		return workerState{}
	}
	raw, ok := readiness[workerStateKey]
	if !ok || raw == nil {
		return workerState{}
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return workerState{}
	}
	var state workerState
	if err := json.Unmarshal(encoded, &state); err != nil {
		return workerState{}
	}
	return state
}

func workerStateJSON(state workerState) (string, map[string]any, error) {
	encoded, err := json.Marshal(state)
	if err != nil {
		return "", nil, err
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		return "", nil, err
	}
	return string(encoded), decoded, nil
}

func runFromRow(row *store.PartnerOnboardingRunRow) *ceremony.PartnerOnboardingRun {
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
	return &ceremony.PartnerOnboardingRun{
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

func newLeaseToken() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("partnerworker: lease token: %w", err)
	}
	return hex.EncodeToString(raw[:]), nil
}

// claimRuns atomically selects due runs with FOR UPDATE SKIP LOCKED and writes
// a fenced lease token into readiness_json before committing. A concurrent
// worker either sees the row locked (SKIP LOCKED) or observes the active
// lease and never claims the same run twice.
func (w *Worker) claimRuns(ctx context.Context, now time.Time, limit int) ([]claimedRun, error) {
	if limit <= 0 {
		limit = 1
	}
	tx, err := w.store.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	rows, err := tx.Query(ctx, claimCandidatesSQL, now.UTC(), limit, w.cfg.MaxAttempts)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, limit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	claims := make([]claimedRun, 0, len(ids))
	for _, id := range ids {
		row, err := w.store.LoadPartnerOnboardingRunForUpdate(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		if row == nil {
			continue
		}
		token, err := newLeaseToken()
		if err != nil {
			return nil, err
		}
		state := parseWorkerState(row.Readiness)
		state.Owner = w.cfg.OwnerID
		state.Token = token
		leaseUntil := now.UTC().Add(w.cfg.LeaseDuration)
		state.LeaseUntil = &leaseUntil
		updatedAt := now.UTC()
		state.UpdatedAt = &updatedAt
		encoded, decoded, err := workerStateJSON(state)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, setWorkerStateSQL, id, encoded); err != nil {
			return nil, err
		}
		readiness := cloneReadiness(row.Readiness)
		readiness[workerStateKey] = decoded
		row.Readiness = readiness
		claims = append(claims, claimedRun{
			run: runFromRow(row), token: token, state: state,
		})
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return claims, nil
}

// releaseLease clears the lease fields while preserving attempts/backoff/
// terminal metadata and fences the write on the old lease token.
func (w *Worker) releaseLease(ctx context.Context, id, token string, state workerState, now time.Time) (bool, error) {
	state.Owner = ""
	state.Token = ""
	state.LeaseUntil = nil
	updatedAt := now.UTC()
	state.UpdatedAt = &updatedAt
	encoded, _, err := workerStateJSON(state)
	if err != nil {
		return false, err
	}
	tag, err := w.store.Pool().Exec(ctx, setLeasedWorkerStateSQL, id, encoded, token)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// persistLeasedState updates worker metadata while keeping the current lease
// and fencing on the lease token.
func (w *Worker) persistLeasedState(ctx context.Context, id, token string, state workerState, now time.Time) (bool, error) {
	updatedAt := now.UTC()
	state.UpdatedAt = &updatedAt
	encoded, _, err := workerStateJSON(state)
	if err != nil {
		return false, err
	}
	tag, err := w.store.Pool().Exec(ctx, setLeasedWorkerStateSQL, id, encoded, token)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// leaseHeld reports whether token is still the active lease owner for id and
// the lease has not expired according to the worker clock.
func (w *Worker) leaseHeld(ctx context.Context, id, token string, now time.Time) (bool, error) {
	var storedToken, leaseUntilRaw string
	err := w.store.Pool().QueryRow(ctx, `SELECT COALESCE(readiness_json->'partner_worker'->>'token', ''),
		COALESCE(readiness_json->'partner_worker'->>'lease_until', '')
		FROM auth.partner_onboarding_runs WHERE id = $1::uuid`, id).Scan(&storedToken, &leaseUntilRaw)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if storedToken == "" || storedToken != token {
		return false, nil
	}
	if leaseUntilRaw == "" {
		return false, nil
	}
	until, err := time.Parse(time.RFC3339Nano, leaseUntilRaw)
	if err != nil {
		return false, nil
	}
	return until.After(now.UTC()), nil
}

func (w *Worker) loadRun(ctx context.Context, id string) (*ceremony.PartnerOnboardingRun, error) {
	row, err := w.store.LoadPartnerOnboardingRun(ctx, w.store.Pool(), id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ceremony.ErrPartnerOnboardingNotFound
	}
	return runFromRow(row), nil
}

type acceptedAdminInvite struct {
	ID         string
	AcceptedBy string
}

// acceptedAdminInvite polls the governed partner_admin_invites table for the
// accepted first-administrator invitation bound to the partner and draft
// email. No external call is required; absence simply defers the gate.
func (w *Worker) acceptedAdminInvite(ctx context.Context, partnerID, email string) (*acceptedAdminInvite, error) {
	partnerID = strings.TrimSpace(partnerID)
	email = strings.ToLower(strings.TrimSpace(email))
	if partnerID == "" || email == "" {
		return nil, nil
	}
	var invite acceptedAdminInvite
	err := w.store.Pool().QueryRow(ctx, `SELECT id::text, COALESCE(accepted_by, '')
		FROM auth.partner_admin_invites
		WHERE partner_id = $1::uuid
			AND lower(email) = $2
			AND status = 'accepted'
			AND COALESCE(accepted_by, '') <> ''
		ORDER BY accepted_at DESC NULLS LAST, created_at DESC, id DESC
		LIMIT 1`, partnerID, email).Scan(&invite.ID, &invite.AcceptedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(invite.ID) == "" || strings.TrimSpace(invite.AcceptedBy) == "" {
		return nil, nil
	}
	return &invite, nil
}
