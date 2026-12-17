package evidence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// OutboxRecord is one canonical base.outbox row to stage inside the caller's
// transaction. Module maps to the outbox `schema` column (the originating
// module schema, default "auth").
type OutboxRecord struct {
	Module         string
	Aggregate      string
	EventType      string
	Payload        map[string]any
	IdempotencyKey string
}

// OutboxWriter writes idempotent rows into the canonical base.outbox table.
// Duplicate idempotency keys are ignored (ON CONFLICT DO NOTHING) and report
// inserted=false so replay is a no-op.
type OutboxWriter struct {
	schema string
}

// NewOutboxWriter returns a writer targeting base.outbox unless overridden
// with WithOutboxSchema.
func NewOutboxWriter(opts ...Option) *OutboxWriter {
	cfg := newConfig(opts)
	return &OutboxWriter{schema: cfg.outboxSchema}
}

// Schema returns the configured outbox schema name.
func (w *OutboxWriter) Schema() string {
	if w == nil || strings.TrimSpace(w.schema) == "" {
		return DefaultOutboxSchema
	}
	return w.schema
}

// EnsureSchema applies the canonical outbox DDL for this writer's schema.
func (w *OutboxWriter) EnsureSchema(ctx context.Context, ex Execer) error {
	return EnsureSchema(ctx, ex, w.Schema())
}

// Write inserts one outbox row using ex (the caller transaction). It returns
// true when a new row was inserted and false when an existing idempotency key
// made the write a replay no-op.
func (w *OutboxWriter) Write(ctx context.Context, ex Execer, record OutboxRecord) (bool, error) {
	if ex == nil {
		return false, errors.New("evidence: outbox write requires an execer")
	}
	schema, err := normalizeSchema(w.Schema())
	if err != nil {
		return false, err
	}
	record.Module = strings.TrimSpace(record.Module)
	if record.Module == "" {
		record.Module = "auth"
	}
	if len(record.Module) > 120 {
		return false, errors.New("evidence: outbox module/schema column exceeds 120 bytes")
	}
	record.EventType = strings.TrimSpace(record.EventType)
	if record.EventType == "" {
		return false, errors.New("evidence: outbox event type is required")
	}
	if len(record.EventType) > 200 || strings.ContainsAny(record.EventType, " \t\r\n") {
		return false, fmt.Errorf("evidence: invalid outbox event type %q", record.EventType)
	}
	record.IdempotencyKey = strings.TrimSpace(record.IdempotencyKey)
	if record.IdempotencyKey == "" {
		return false, errors.New("evidence: outbox idempotency key is required")
	}
	if len(record.IdempotencyKey) > 512 || strings.ContainsAny(record.IdempotencyKey, "\x00\r\n") {
		return false, errors.New("evidence: outbox idempotency key is invalid")
	}
	if len(record.Payload) == 0 {
		return false, errors.New("evidence: outbox payload is required")
	}
	record.Aggregate = truncateString(strings.TrimSpace(record.Aggregate), 512)
	payload := sanitizePayloadMap(record.Payload)
	encoded, err := json.Marshal(payload)
	if err != nil {
		return false, fmt.Errorf("evidence: encode outbox payload: %w", err)
	}
	if len(encoded) == 0 || string(encoded) == "null" {
		return false, errors.New("evidence: outbox payload must be a JSON object")
	}
	tag, err := ex.Exec(ctx, `INSERT INTO `+schema+`.outbox
		(id, schema, aggregate, type, payload, idempotency_key, status)
		VALUES (gen_random_uuid(), $1, $2, $3, $4::jsonb, $5, 'pending')
		ON CONFLICT (idempotency_key) DO NOTHING`,
		record.Module, record.Aggregate, record.EventType, string(encoded), record.IdempotencyKey)
	if err != nil {
		return false, fmt.Errorf("evidence: write outbox %q: %w", record.EventType, err)
	}
	return tag.RowsAffected() > 0, nil
}
