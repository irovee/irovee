package ceremony

// Partner lifecycle evidence hook. Ceremonies never write directly to
// audit/outbox schemas; callers can inject an explicit sink that records
// partner lifecycle events inside the same Auth transaction via the provided
// Querier. Absent wiring is a no-op so the pilot stays self-contained.

import (
	"context"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
	"github.com/irovee/starter-base/httpx"
)

// PartnerLifecycleEvent is one partner lifecycle transition emitted inside
// the owning transaction.
type PartnerLifecycleEvent struct {
	Action       string
	ActorID      string
	TenantID     string
	TargetType   string
	TargetID     string
	PartnerID    string
	OnboardingID string
	Metadata     map[string]any
	OccurredAt   time.Time
}

// PartnerLifecycleAuditHook records partner lifecycle evidence. The provided
// Querier is the active Auth transaction so implementations can write audit /
// outbox rows atomically; failures roll the transition back.
type PartnerLifecycleAuditHook interface {
	RecordPartnerLifecycleEvent(ctx context.Context, tx store.Querier, event PartnerLifecycleEvent) error
}

// PartnerLifecycleAuditFunc adapts a function to PartnerLifecycleAuditHook.
type PartnerLifecycleAuditFunc func(ctx context.Context, tx store.Querier, event PartnerLifecycleEvent) error

// RecordPartnerLifecycleEvent implements PartnerLifecycleAuditHook.
func (fn PartnerLifecycleAuditFunc) RecordPartnerLifecycleEvent(ctx context.Context, tx store.Querier, event PartnerLifecycleEvent) error {
	if fn == nil {
		return nil
	}
	return fn(ctx, tx, event)
}

func emitPartnerLifecycleEvent(ctx context.Context, hook PartnerLifecycleAuditHook, tx store.Querier, event PartnerLifecycleEvent) error {
	if hook == nil {
		return nil
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}
	if event.TenantID == "" {
		if claims, ok := httpx.ClaimsFromContext(ctx); ok && claims != nil {
			event.TenantID = claims.TenantID
		}
	}
	if event.Metadata != nil {
		copied := make(map[string]any, len(event.Metadata))
		for key, value := range event.Metadata {
			copied[key] = value
		}
		event.Metadata = copied
	}
	return hook.RecordPartnerLifecycleEvent(ctx, tx, event)
}
