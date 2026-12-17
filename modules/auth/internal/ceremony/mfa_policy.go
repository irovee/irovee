package ceremony

// Wave-3b MFA policy evaluation: required flag, enrollment state, and a
// bounded grace window for users who have not enrolled yet. Policies
// are tenant-scoped; tenant authority comes from token context and the
// actor must hold a live tenant membership.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

// MFADefaultGraceWindow bounds how long a user may continue without an
// enrolled MFA factor after a tenant policy first requires MFA.
const MFADefaultGraceWindow = 7 * 24 * time.Hour

var (
	mfaDefaultAllowedFactors = []string{mfaProviderTOTP}
	mfaDefaultStepUpActions  = []string{"mfa.enroll", "mfa.recovery_codes", "mfa.factor_delete"}
)

// MFAPolicyRequest is the governed upsert payload.
type MFAPolicyRequest struct {
	Required       bool     `json:"required"`
	AllowedFactors []string `json:"allowed_factors"`
	StepUpActions  []string `json:"step_up_actions"`
}

// MFAPolicyResponse is the safe policy projection.
type MFAPolicyResponse struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	Required       bool      `json:"required"`
	AllowedFactors []string  `json:"allowed_factors"`
	StepUpActions  []string  `json:"step_up_actions"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// MFAPolicyEvaluation describes the effective MFA requirement for one
// tenant member.
type MFAPolicyEvaluation struct {
	TenantID          string     `json:"tenant_id"`
	PolicyID          string     `json:"policy_id,omitempty"`
	Required          bool       `json:"required"`
	Enrolled          bool       `json:"enrolled"`
	ActiveFactorCount int        `json:"active_factor_count"`
	WithinGrace       bool       `json:"within_grace"`
	GraceUntil        *time.Time `json:"grace_until,omitempty"`
	MustChallenge     bool       `json:"must_challenge"`
	MustEnroll        bool       `json:"must_enroll"`
	AllowedWithoutMFA bool       `json:"allowed_without_mfa"`
	AllowedFactors    []string   `json:"allowed_factors"`
	StepUpActions     []string   `json:"step_up_actions"`
	PolicyUpdatedAt   time.Time  `json:"policy_updated_at,omitempty"`
	EnforcedAt        string     `json:"enforced,omitempty"`
}

func mfaNormalizeList(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, raw := range values {
		v := strings.TrimSpace(raw)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func mfaParseList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []string{}
	}
	if out == nil {
		return []string{}
	}
	return out
}

func mfaMarshalList(values []string) (string, error) {
	if values == nil {
		values = []string{}
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func mfaPolicyResponse(p *store.MFAPolicyRow) MFAPolicyResponse {
	if p == nil {
		return MFAPolicyResponse{}
	}
	return MFAPolicyResponse{
		ID: p.ID, TenantID: p.TenantID, Required: p.Required,
		AllowedFactors: mfaParseList(p.AllowedFactorsJSON),
		StepUpActions:  mfaParseList(p.StepUpActionsJSON),
		CreatedAt:      p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

// GetMFAPolicy returns the tenant policy or the documented default when
// no policy row exists yet.
func GetMFAPolicy(ctx context.Context, st *store.Store, q store.Querier, tenantID string, now time.Time) (MFAPolicyResponse, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return MFAPolicyResponse{}, errors.New("ceremony: tenant is required (from token context)")
	}
	if _, ok, err := st.ResolveTenantApplicationContext(ctx, q, tenantID); err != nil {
		return MFAPolicyResponse{}, err
	} else if !ok {
		return MFAPolicyResponse{}, ErrTokenUnknown
	}
	row, ok, err := st.LoadMFAPolicy(ctx, q, tenantID)
	if err != nil {
		return MFAPolicyResponse{}, err
	}
	if !ok {
		return MFAPolicyResponse{
			TenantID: tenantID, Required: false,
			AllowedFactors: append([]string(nil), mfaDefaultAllowedFactors...),
			StepUpActions:  append([]string(nil), mfaDefaultStepUpActions...),
			CreatedAt:      now, UpdatedAt: now,
		}, nil
	}
	return mfaPolicyResponse(row), nil
}

// UpsertMFAPolicy validates and persists the tenant policy. The actor
// must be a live tenant member; tenant comes from token context.
func UpsertMFAPolicy(ctx context.Context, st *store.Store, tx pgx.Tx, tenantID, actorID string, req MFAPolicyRequest, now time.Time) (MFAPolicyResponse, error) {
	tenantID = strings.TrimSpace(tenantID)
	actorID = strings.TrimSpace(actorID)
	if tenantID == "" || actorID == "" {
		return MFAPolicyResponse{}, errors.New("ceremony: tenant and actor are required (from token context)")
	}
	if _, ok, err := st.ResolveTenantApplicationContext(ctx, tx, tenantID); err != nil {
		return MFAPolicyResponse{}, err
	} else if !ok {
		return MFAPolicyResponse{}, ErrTokenUnknown
	}
	member, err := st.IsTenantMember(ctx, tx, tenantID, actorID, now)
	if err != nil {
		return MFAPolicyResponse{}, err
	}
	if !member {
		return MFAPolicyResponse{}, errors.New("ceremony: tenant membership required")
	}
	allowed := mfaNormalizeList(req.AllowedFactors)
	if len(allowed) == 0 {
		allowed = append([]string(nil), mfaDefaultAllowedFactors...)
	}
	for _, provider := range allowed {
		if provider == mfaProviderLegacyAuthy {
			return MFAPolicyResponse{}, fmt.Errorf("%w: legacy Authy API is disabled", ErrMFAUnsupportedFactor)
		}
		if provider != mfaProviderTOTP && provider != mfaProviderInternalTOTP {
			return MFAPolicyResponse{}, fmt.Errorf("%w: %s", ErrMFAUnsupportedFactor, provider)
		}
	}
	actions := mfaNormalizeList(req.StepUpActions)
	if len(actions) == 0 {
		actions = append([]string(nil), mfaDefaultStepUpActions...)
	}
	allowedJSON, err := mfaMarshalList(allowed)
	if err != nil {
		return MFAPolicyResponse{}, err
	}
	actionsJSON, err := mfaMarshalList(actions)
	if err != nil {
		return MFAPolicyResponse{}, err
	}
	id, err := newV7(now)
	if err != nil {
		return MFAPolicyResponse{}, err
	}
	row := &store.MFAPolicyRow{
		ID: id, TenantID: tenantID, Required: req.Required,
		AllowedFactorsJSON: allowedJSON, StepUpActionsJSON: actionsJSON,
		UpdatedBy: actorID, UpdatedAt: now,
	}
	if err := st.UpsertMFAPolicy(ctx, tx, row); err != nil {
		return MFAPolicyResponse{}, err
	}
	return mfaPolicyResponse(row), nil
}

// EvaluateMFAPolicy evaluates the tenant policy with the default grace
// window.
func EvaluateMFAPolicy(ctx context.Context, st *store.Store, q store.Querier, tenantID, accountID string, now time.Time) (MFAPolicyEvaluation, error) {
	return EvaluateMFAPolicyWithGrace(ctx, st, q, tenantID, accountID, MFADefaultGraceWindow, now)
}

// EvaluateMFAPolicyWithGrace evaluates required/enrolled/grace state:
//   - required=false: allowed without MFA, no enrollment requirement.
//   - required && enrolled: MustChallenge=true (MFA challenge required).
//   - required && !enrolled && now < policy.updated_at+grace: within
//     grace (allowed without MFA, enrollment encouraged).
//   - required && !enrolled && past grace (or graceWindow<=0):
//     MustEnroll=true.
func EvaluateMFAPolicyWithGrace(ctx context.Context, st *store.Store, q store.Querier, tenantID, accountID string, graceWindow time.Duration, now time.Time) (MFAPolicyEvaluation, error) {
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	if tenantID == "" || accountID == "" {
		return MFAPolicyEvaluation{}, errors.New("ceremony: tenant and account are required (from token context)")
	}
	if _, ok, err := st.ResolveTenantApplicationContext(ctx, q, tenantID); err != nil {
		return MFAPolicyEvaluation{}, err
	} else if !ok {
		return MFAPolicyEvaluation{}, ErrTokenUnknown
	}
	member, err := st.IsTenantMember(ctx, q, tenantID, accountID, now)
	if err != nil {
		return MFAPolicyEvaluation{}, err
	}
	if !member {
		return MFAPolicyEvaluation{}, errors.New("ceremony: tenant membership required")
	}
	row, ok, err := st.LoadMFAPolicy(ctx, q, tenantID)
	if err != nil {
		return MFAPolicyEvaluation{}, err
	}
	count, err := st.CountMFAAuthenticators(ctx, q, tenantID, accountID, []string{"totp", "passkey"}, []string{mfaFactorActive})
	if err != nil {
		return MFAPolicyEvaluation{}, err
	}
	out := MFAPolicyEvaluation{
		TenantID: tenantID, Enrolled: count > 0, ActiveFactorCount: count,
		AllowedFactors: append([]string(nil), mfaDefaultAllowedFactors...),
		StepUpActions:  append([]string(nil), mfaDefaultStepUpActions...),
	}
	if !ok {
		out.Required = false
		out.AllowedWithoutMFA = true
		out.EnforcedAt = "none"
		return out, nil
	}
	out.PolicyID = row.ID
	out.PolicyUpdatedAt = row.UpdatedAt
	out.Required = row.Required
	out.AllowedFactors = mfaParseList(row.AllowedFactorsJSON)
	out.StepUpActions = mfaParseList(row.StepUpActionsJSON)
	if !row.Required {
		out.AllowedWithoutMFA = true
		out.EnforcedAt = "none"
		return out, nil
	}
	if out.Enrolled {
		out.MustChallenge = true
		out.AllowedWithoutMFA = false
		out.EnforcedAt = "challenge"
		return out, nil
	}
	if graceWindow > 0 {
		until := row.UpdatedAt.Add(graceWindow)
		out.GraceUntil = &until
		if now.Before(until) {
			out.WithinGrace = true
			out.AllowedWithoutMFA = true
			out.EnforcedAt = "grace_allow"
			return out, nil
		}
	}
	out.MustEnroll = true
	out.AllowedWithoutMFA = false
	out.EnforcedAt = "enroll"
	return out, nil
}

// MFAPolicyRequiresMFA mirrors the carried legacy helper: MFA is
// required for the user when the tenant policy requires MFA and the
// user has an active factor enrolled.
func MFAPolicyRequiresMFA(ctx context.Context, st *store.Store, q store.Querier, tenantID, accountID string, now time.Time) (bool, error) {
	eval, err := EvaluateMFAPolicy(ctx, st, q, tenantID, accountID, now)
	if err != nil {
		return false, err
	}
	return eval.MustChallenge, nil
}
