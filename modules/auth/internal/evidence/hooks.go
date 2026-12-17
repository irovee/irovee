package evidence

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// HookEvent is the canonical non-sensitive mutation evidence emitted by OSS
// ceremony audit hooks. TenantID is optional for platform/partner-scoped
// events (where auth.security_events has no tenant) and required by the
// tenant-scoped adapters; non-empty values must be UUIDv7 tenants.
type HookEvent struct {
	EventID    string
	Action     string
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

// HookRecorder writes mutation evidence to base.outbox and, when an event is
// tenant-scoped, to auth.security_events inside the provided transaction.
type HookRecorder struct {
	cfg     config
	allowed map[string]struct{}
	outbox  *OutboxWriter
	audit   *AuditWriter
}

// NewHookRecorder returns a recorder using the closed event/metadata
// allowlists and canonical base.outbox.
func NewHookRecorder(opts ...Option) *HookRecorder {
	cfg := newConfig(opts)
	out := &HookRecorder{
		cfg:     cfg,
		allowed: cfg.allowedEventTypes(),
		outbox:  NewOutboxWriter(opts...),
		audit:   NewAuditWriter(opts...),
	}
	return out
}

// RecordEvent stages outbox + security-event evidence using ex. A validation
// or SQL error is returned so the caller transaction rolls back (fail closed).
func (r *HookRecorder) RecordEvent(ctx context.Context, ex Querier, event HookEvent) error {
	if ex == nil {
		return errors.New("evidence: hook audit requires an active transaction")
	}
	if r == nil {
		r = NewHookRecorder()
	}
	event.Action = strings.TrimSpace(event.Action)
	if event.Action == "" {
		return errors.New("evidence: hook audit action is required")
	}
	if !isAllowedEventType(event.Action, r.allowed) {
		return fmt.Errorf("evidence: hook audit action %q is not allowlisted", event.Action)
	}
	event.TenantID = normalizeUUID(event.TenantID)
	if event.TenantID != "" && !isUUIDv7(event.TenantID) {
		return errors.New("evidence: hook audit tenant_id must be a UUIDv7 tenant")
	}
	event.ActorID = strings.TrimSpace(event.ActorID)
	if len(event.ActorID) > 200 || strings.ContainsAny(event.ActorID, "\x00\r\n") {
		return errors.New("evidence: hook audit actor_id is invalid")
	}
	event.TargetType = truncateString(strings.TrimSpace(event.TargetType), 120)
	event.TargetID = truncateString(strings.TrimSpace(event.TargetID), 200)
	if strings.ContainsAny(event.TargetType+event.TargetID, "\x00\r\n") {
		return errors.New("evidence: hook audit target is invalid")
	}
	event.Outcome = strings.ToLower(strings.TrimSpace(event.Outcome))
	if event.Outcome == "" {
		event.Outcome = "success"
	}
	switch event.Outcome {
	case "success", "denied", "failure":
	default:
		return fmt.Errorf("evidence: unsupported hook audit outcome %q", event.Outcome)
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = r.cfg.now()
	}
	event.OccurredAt = event.OccurredAt.UTC()

	safeMetadata := sanitizeHookMetadata(event.Metadata)

	event.EventID = strings.TrimSpace(event.EventID)
	var idempotencyKey string
	if event.EventID != "" {
		if len(event.EventID) > 200 || strings.ContainsAny(event.EventID, "\x00\r\n") {
			return errors.New("evidence: hook audit event_id is invalid")
		}
		idempotencyKey = "auth.hook:" + event.EventID
	} else {
		keyMaterial := map[string]any{
			"action":      event.Action,
			"tenant_id":   event.TenantID,
			"actor_id":    event.ActorID,
			"target_type": event.TargetType,
			"target_id":   event.TargetID,
			"outcome":     event.Outcome,
			"occurred_at": event.OccurredAt.Format(time.RFC3339Nano),
			"metadata":    safeMetadata,
		}
		raw, err := json.Marshal(keyMaterial)
		if err != nil {
			return fmt.Errorf("evidence: encode hook audit idempotency material: %w", err)
		}
		sum := sha256.Sum256(raw)
		digest := hex.EncodeToString(sum[:])
		event.EventID = deterministicUUIDv7("auth.hook:" + digest)
		idempotencyKey = "auth.hook:" + digest
	}

	payload := map[string]any{
		"event_id":      event.EventID,
		"event_type":    event.Action,
		"action":        event.Action,
		"actor_id":      event.ActorID,
		"target_type":   event.TargetType,
		"target_id":     event.TargetID,
		"outcome":       event.Outcome,
		"occurred_at":   event.OccurredAt.Format(time.RFC3339Nano),
		"source_module": "auth",
		"metadata":      safeMetadata,
	}
	if event.TenantID != "" {
		payload["tenant_id"] = event.TenantID
	}
	aggregate := event.TargetType
	if event.TargetID != "" {
		aggregate = event.TargetType + ":" + event.TargetID
	}
	if aggregate == "" || aggregate == ":" {
		aggregate = event.Action
	}
	if _, err := r.outbox.Write(ctx, ex, OutboxRecord{
		Module:         "auth",
		Aggregate:      aggregate,
		EventType:      event.Action,
		Payload:        payload,
		IdempotencyKey: idempotencyKey,
	}); err != nil {
		return err
	}

	if event.TenantID != "" {
		decision := "allow"
		switch event.Outcome {
		case "denied", "failure":
			decision = "deny"
		}
		auditMetadata := make(map[string]any, len(safeMetadata)+4)
		for key, value := range safeMetadata {
			auditMetadata[key] = value
		}
		auditMetadata["target_type"] = event.TargetType
		auditMetadata["target_id"] = event.TargetID
		auditMetadata["outcome"] = event.Outcome
		if err := r.audit.Write(ctx, ex, AuditEvent{
			EventID:    event.EventID,
			EventType:  event.Action,
			TenantID:   event.TenantID,
			ActorID:    event.ActorID,
			Decision:   decision,
			OccurredAt: event.OccurredAt,
			Metadata:   auditMetadata,
		}); err != nil {
			return err
		}
	}
	return nil
}

// recordWithDefault uses a transaction bound to ctx when present; otherwise
// it runs on defaultQ (opening a local transaction when defaultQ is a pool).
func (r *HookRecorder) recordWithDefault(ctx context.Context, defaultQ Querier, event HookEvent) error {
	return runWithQuerier(ctx, defaultQ, func(runCtx context.Context, q Querier) error {
		return r.RecordEvent(runCtx, q, event)
	})
}
