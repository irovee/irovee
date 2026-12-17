package evidence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// AuditEvent is one validated auth.security_events row. TenantID is always
// required and must be a UUIDv7-shaped tenant identifier (pilot check).
// EventType is constrained to the closed allowlist; Metadata keys are
// constrained to the safe allowlist and may not contain sensitive payloads.
type AuditEvent struct {
	EventID     string
	EventType   string
	TenantID    string
	ActorID     string
	Decision    string
	ReasonCodes []string
	OccurredAt  time.Time
	Metadata    map[string]any
}

// AuditWriter persists validated security/audit events into
// auth.security_events.
type AuditWriter struct {
	allowed map[string]struct{}
	now     func() time.Time
}

// NewAuditWriter returns a strict auth.security_events writer.
func NewAuditWriter(opts ...Option) *AuditWriter {
	cfg := newConfig(opts)
	return &AuditWriter{allowed: cfg.allowedEventTypes(), now: cfg.now}
}

// Write stages one auth.security_events row using ex (the caller
// transaction). When EventID is set the insert is replay-idempotent on
// (tenant_id, event_type, metadata->>'event_id').
func (w *AuditWriter) Write(ctx context.Context, ex Execer, event AuditEvent) error {
	_, err := w.write(ctx, ex, event)
	return err
}

// WriteTx is an explicit-transaction alias for Write.
func (w *AuditWriter) WriteTx(ctx context.Context, tx pgx.Tx, event AuditEvent) error {
	return w.Write(ctx, tx, event)
}

func (w *AuditWriter) write(ctx context.Context, ex Execer, event AuditEvent) (bool, error) {
	if ex == nil {
		return false, errors.New("evidence: security event write requires an execer")
	}
	if w == nil {
		w = NewAuditWriter()
	}
	event.EventType = strings.TrimSpace(event.EventType)
	if event.EventType == "" {
		return false, errors.New("evidence: security event type is required")
	}
	if !isAllowedEventType(event.EventType, w.allowed) {
		return false, fmt.Errorf("evidence: event type %q is not allowlisted", event.EventType)
	}
	event.TenantID = normalizeUUID(event.TenantID)
	if !isUUIDv7(event.TenantID) {
		return false, errors.New("evidence: security event tenant_id must be a UUIDv7 tenant")
	}
	event.Decision = strings.ToLower(strings.TrimSpace(event.Decision))
	if event.Decision == "" {
		event.Decision = "allow"
	}
	switch event.Decision {
	case "allow", "challenge", "deny", "monitor":
	default:
		return false, fmt.Errorf("evidence: unsupported security event decision %q", event.Decision)
	}
	event.EventID = strings.TrimSpace(event.EventID)
	if len(event.EventID) > 200 || strings.ContainsAny(event.EventID, "\x00\r\n") {
		return false, errors.New("evidence: security event event_id is invalid")
	}
	event.ActorID = strings.TrimSpace(event.ActorID)
	if len(event.ActorID) > 200 || strings.ContainsAny(event.ActorID, "\x00\r\n") {
		return false, errors.New("evidence: security event actor_id is invalid")
	}
	now := time.Now().UTC()
	if w != nil && w.now != nil {
		now = w.now()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = now
	}
	event.OccurredAt = event.OccurredAt.UTC()

	reasonCodes := make([]string, 0, len(event.ReasonCodes))
	for _, raw := range event.ReasonCodes {
		code := strings.TrimSpace(raw)
		if code == "" || len(code) > 200 {
			return false, errors.New("evidence: security event reason code must be 1..200 bytes")
		}
		reasonCodes = append(reasonCodes, code)
	}

	metadata := make(map[string]any, len(event.Metadata)+2)
	for rawKey, value := range event.Metadata {
		key := strings.TrimSpace(rawKey)
		if key == "" {
			return false, errors.New("evidence: security event metadata key is empty")
		}
		if isSensitiveKey(key) || !isAllowedMetadataKey(key) {
			return false, fmt.Errorf("evidence: security event metadata key %q is not allowed", key)
		}
		safe, ok := normalizeScalarMetadataValue(value)
		if !ok {
			return false, fmt.Errorf("evidence: security event metadata key %q must hold a benign scalar value", key)
		}
		metadata[key] = safe
	}
	if event.EventID != "" {
		metadata["event_id"] = event.EventID
	}
	userID := ""
	if event.ActorID != "" {
		metadata["actor_id"] = event.ActorID
		if isUUID(event.ActorID) {
			userID = normalizeUUID(event.ActorID)
		}
	}
	encodedMetadata, err := json.Marshal(metadata)
	if err != nil {
		return false, fmt.Errorf("evidence: encode security event metadata: %w", err)
	}
	encodedReasons, err := json.Marshal(reasonCodes)
	if err != nil {
		return false, fmt.Errorf("evidence: encode security event reason codes: %w", err)
	}
	tag, err := ex.Exec(ctx, `INSERT INTO auth.security_events
		(id, tenant_id, event_type, user_id, decision, reason_codes, occurred_at, metadata)
		SELECT gen_random_uuid(), $1::uuid, $2::text, NULLIF($3, '')::uuid, $4::text, $5::jsonb, $6, $7::jsonb
		WHERE $8::text = '' OR NOT EXISTS (
			SELECT 1 FROM auth.security_events
			WHERE tenant_id = $1::uuid AND event_type = $2::text AND metadata->>'event_id' = $8::text
		)`,
		event.TenantID, event.EventType, userID, event.Decision,
		string(encodedReasons), event.OccurredAt, string(encodedMetadata), event.EventID)
	if err != nil {
		return false, fmt.Errorf("evidence: write security event %q: %w", event.EventType, err)
	}
	return tag.RowsAffected() > 0, nil
}
