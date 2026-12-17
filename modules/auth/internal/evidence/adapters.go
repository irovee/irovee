package evidence

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

// PartnerLifecycleAuditAdapter implements ceremony.PartnerLifecycleAuditHook.
// The explicit tx passed by the ceremony is always used, so evidence commits
// and rolls back with the partner lifecycle mutation.
type PartnerLifecycleAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewPartnerLifecycleAuditAdapter(defaultQ Querier, opts ...Option) *PartnerLifecycleAuditAdapter {
	return &PartnerLifecycleAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

var _ ceremony.PartnerLifecycleAuditHook = (*PartnerLifecycleAuditAdapter)(nil)

func (a *PartnerLifecycleAuditAdapter) RecordPartnerLifecycleEvent(ctx context.Context, tx store.Querier, event ceremony.PartnerLifecycleEvent) error {
	if a == nil {
		return errors.New("evidence: partner lifecycle audit adapter is nil")
	}
	hookEvent := HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: "success", Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	}
	if tx == nil {
		return a.rec.recordWithDefault(ctx, a.defaultQ, hookEvent)
	}
	return a.rec.RecordEvent(ctx, tx, hookEvent)
}

// PlatformAdminAuditAdapter implements ceremony.PlatformAdminAuditHook.
// Platform-admin mutations are platform-scoped (no tenant), so evidence is
// written to base.outbox only. Callers in a mutation transaction bind that
// transaction with WithTx(ctx, tx) so failures roll back the mutation.
type PlatformAdminAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewPlatformAdminAuditAdapter(defaultQ Querier, opts ...Option) *PlatformAdminAuditAdapter {
	return &PlatformAdminAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

var _ ceremony.PlatformAdminAuditHook = (*PlatformAdminAuditAdapter)(nil)

func (a *PlatformAdminAuditAdapter) RecordPlatformAdminMutation(ctx context.Context, event ceremony.PlatformAdminAuditEvent) error {
	if a == nil {
		return errors.New("evidence: platform admin audit adapter is nil")
	}
	return a.rec.recordWithDefault(ctx, a.defaultQ, HookEvent{
		Action: event.Action, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	})
}

// TenantMemberAuditAdapter implements ceremony.TenantMemberAuditHook.
type TenantMemberAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewTenantMemberAuditAdapter(defaultQ Querier, opts ...Option) *TenantMemberAuditAdapter {
	return &TenantMemberAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

var _ ceremony.TenantMemberAuditHook = (*TenantMemberAuditAdapter)(nil)

func (a *TenantMemberAuditAdapter) RecordTenantMemberMutation(ctx context.Context, event ceremony.TenantMemberAuditEvent) error {
	if a == nil {
		return errors.New("evidence: tenant member audit adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	return a.rec.recordWithDefault(ctx, a.defaultQ, HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	})
}

// TenantInviteAuditAdapter implements ceremony.TenantInviteAuditHook.
type TenantInviteAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewTenantInviteAuditAdapter(defaultQ Querier, opts ...Option) *TenantInviteAuditAdapter {
	return &TenantInviteAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

var _ ceremony.TenantInviteAuditHook = (*TenantInviteAuditAdapter)(nil)

func (a *TenantInviteAuditAdapter) RecordTenantInviteMutation(ctx context.Context, event ceremony.TenantInviteAuditEvent) error {
	if a == nil {
		return errors.New("evidence: tenant invite audit adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	return a.rec.recordWithDefault(ctx, a.defaultQ, HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	})
}

// TenantOnboardingAuditAdapter implements ceremony.TenantOnboardingAuditHook.
type TenantOnboardingAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewTenantOnboardingAuditAdapter(defaultQ Querier, opts ...Option) *TenantOnboardingAuditAdapter {
	return &TenantOnboardingAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

var _ ceremony.TenantOnboardingAuditHook = (*TenantOnboardingAuditAdapter)(nil)

func (a *TenantOnboardingAuditAdapter) RecordTenantOnboardingMutation(ctx context.Context, event ceremony.TenantOnboardingAuditEvent) error {
	if a == nil {
		return errors.New("evidence: tenant onboarding audit adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	return a.rec.recordWithDefault(ctx, a.defaultQ, HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	})
}

// Domain event types for ceremonies that do not yet declare audit hook
// interfaces in the frozen ceremony package. They carry the same safe shape
// as the existing hooks; adapters take the caller transaction explicitly (or
// resolve one bound with WithTx).
type SupportDelegationAuditEvent struct {
	Action     string
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

type ModuleEntitlementAuditEvent struct {
	Action     string
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

type ModulePurgeAuditEvent struct {
	Action     string
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

type TenantDeletionAuditEvent struct {
	Action     string
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

type SupportDelegationAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewSupportDelegationAuditAdapter(defaultQ Querier, opts ...Option) *SupportDelegationAuditAdapter {
	return &SupportDelegationAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

func (a *SupportDelegationAuditAdapter) RecordSupportDelegationMutation(ctx context.Context, tx store.Querier, event SupportDelegationAuditEvent) error {
	if a == nil {
		return errors.New("evidence: support delegation audit adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	return a.record(ctx, tx, HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	})
}

func (a *SupportDelegationAuditAdapter) RecordSupportDelegationEvent(ctx context.Context, event SupportDelegationAuditEvent) error {
	if a == nil {
		return errors.New("evidence: support delegation audit adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	return a.rec.recordWithDefault(ctx, a.defaultQ, HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	})
}

func (a *SupportDelegationAuditAdapter) record(ctx context.Context, tx store.Querier, event HookEvent) error {
	if tx == nil {
		return a.rec.recordWithDefault(ctx, a.defaultQ, event)
	}
	return a.rec.RecordEvent(ctx, tx, event)
}

type ModuleEntitlementAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewModuleEntitlementAuditAdapter(defaultQ Querier, opts ...Option) *ModuleEntitlementAuditAdapter {
	return &ModuleEntitlementAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

func (a *ModuleEntitlementAuditAdapter) RecordModuleEntitlementMutation(ctx context.Context, tx store.Querier, event ModuleEntitlementAuditEvent) error {
	if a == nil {
		return errors.New("evidence: module entitlement audit adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	hookEvent := HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	}
	if tx == nil {
		return a.rec.recordWithDefault(ctx, a.defaultQ, hookEvent)
	}
	return a.rec.RecordEvent(ctx, tx, hookEvent)
}

type ModulePurgeAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewModulePurgeAuditAdapter(defaultQ Querier, opts ...Option) *ModulePurgeAuditAdapter {
	return &ModulePurgeAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

func (a *ModulePurgeAuditAdapter) RecordModulePurgeMutation(ctx context.Context, tx store.Querier, event ModulePurgeAuditEvent) error {
	if a == nil {
		return errors.New("evidence: module purge audit adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	hookEvent := HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	}
	if tx == nil {
		return a.rec.recordWithDefault(ctx, a.defaultQ, hookEvent)
	}
	return a.rec.RecordEvent(ctx, tx, hookEvent)
}

type TenantDeletionAuditAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewTenantDeletionAuditAdapter(defaultQ Querier, opts ...Option) *TenantDeletionAuditAdapter {
	return &TenantDeletionAuditAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

func (a *TenantDeletionAuditAdapter) RecordTenantDeletionMutation(ctx context.Context, tx store.Querier, event TenantDeletionAuditEvent) error {
	if a == nil {
		return errors.New("evidence: tenant deletion audit adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	hookEvent := HookEvent{
		Action: event.Action, TenantID: event.TenantID, ActorID: event.ActorID,
		TargetType: event.TargetType, TargetID: event.TargetID,
		Outcome: event.Outcome, Metadata: event.Metadata, OccurredAt: event.OccurredAt,
	}
	if tx == nil {
		return a.rec.recordWithDefault(ctx, a.defaultQ, hookEvent)
	}
	return a.rec.RecordEvent(ctx, tx, hookEvent)
}

// ModulePurgeDispatchAdapter implements ceremony.ModulePurgeDispatchPort by
// staging the purge_requested lifecycle event in canonical base.outbox using
// the event's deterministic EventID as idempotency key.
type ModulePurgeDispatchAdapter struct {
	rec      *HookRecorder
	defaultQ Querier
}

func NewModulePurgeDispatchAdapter(defaultQ Querier, opts ...Option) *ModulePurgeDispatchAdapter {
	return &ModulePurgeDispatchAdapter{rec: NewHookRecorder(opts...), defaultQ: defaultQ}
}

var _ ceremony.ModulePurgeDispatchPort = (*ModulePurgeDispatchAdapter)(nil)

func (a *ModulePurgeDispatchAdapter) PublishModulePurgeRequested(ctx context.Context, event ceremony.ModulePurgeDispatchEvent) error {
	if a == nil {
		return errors.New("evidence: module purge dispatch adapter is nil")
	}
	if err := requireTenant(event.TenantID); err != nil {
		return err
	}
	hookEvent := HookEvent{
		EventID: event.EventID, Action: event.EventType,
		TenantID: event.TenantID, ActorID: "system",
		TargetType: "module_purge_job", TargetID: event.JobID,
		Outcome: "success", OccurredAt: event.OccurredAt,
		Metadata: map[string]any{
			"job_id": event.JobID, "attempt_id": event.AttemptID,
			"generation": event.Generation, "app_id": event.AppID,
			"module_key": event.ModuleKey, "due_at": event.DueAt.UTC().Format(time.RFC3339Nano),
		},
	}
	return a.rec.recordWithDefault(ctx, a.defaultQ, hookEvent)
}

// Adapters bundles constructors for all OSS Auth evidence hook adapters.
type Adapters struct {
	PartnerLifecycle    *PartnerLifecycleAuditAdapter
	PlatformAdmin       *PlatformAdminAuditAdapter
	TenantMember        *TenantMemberAuditAdapter
	TenantInvite        *TenantInviteAuditAdapter
	TenantOnboarding    *TenantOnboardingAuditAdapter
	SupportDelegation   *SupportDelegationAuditAdapter
	ModuleEntitlement   *ModuleEntitlementAuditAdapter
	ModulePurge         *ModulePurgeAuditAdapter
	TenantDeletion      *TenantDeletionAuditAdapter
	ModulePurgeDispatch *ModulePurgeDispatchAdapter
}

// NewAdapters builds one adapter set sharing the same outbox schema/options.
func NewAdapters(defaultQ Querier, opts ...Option) *Adapters {
	return &Adapters{
		PartnerLifecycle:    NewPartnerLifecycleAuditAdapter(defaultQ, opts...),
		PlatformAdmin:       NewPlatformAdminAuditAdapter(defaultQ, opts...),
		TenantMember:        NewTenantMemberAuditAdapter(defaultQ, opts...),
		TenantInvite:        NewTenantInviteAuditAdapter(defaultQ, opts...),
		TenantOnboarding:    NewTenantOnboardingAuditAdapter(defaultQ, opts...),
		SupportDelegation:   NewSupportDelegationAuditAdapter(defaultQ, opts...),
		ModuleEntitlement:   NewModuleEntitlementAuditAdapter(defaultQ, opts...),
		ModulePurge:         NewModulePurgeAuditAdapter(defaultQ, opts...),
		TenantDeletion:      NewTenantDeletionAuditAdapter(defaultQ, opts...),
		ModulePurgeDispatch: NewModulePurgeDispatchAdapter(defaultQ, opts...),
	}
}

func requireTenant(tenantID string) error {
	normalized := normalizeUUID(tenantID)
	if normalized == "" {
		return errors.New("evidence: tenant-scoped mutation requires a tenant_id")
	}
	if !isUUIDv7(normalized) {
		return fmt.Errorf("evidence: tenant_id %q must be a UUIDv7 tenant", strings.TrimSpace(tenantID))
	}
	return nil
}
