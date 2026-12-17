package evidence

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// DefaultOutboxSchema is the canonical shared outbox schema. The harness
// boot (irovee/app/harness.New) creates this schema and base.outbox using
// starter-base/coord/schema/outbox.up.sql's canonical shape.
const DefaultOutboxSchema = "base"

var schemaNamePattern = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

func normalizeSchema(schema string) (string, error) {
	schema = strings.TrimSpace(schema)
	if schema == "" {
		schema = DefaultOutboxSchema
	}
	if !schemaNamePattern.MatchString(schema) {
		return "", fmt.Errorf("evidence: invalid outbox schema %q", schema)
	}
	return schema, nil
}

// OutboxSchemaSQL returns the canonical base.outbox DDL for schema. It is
// the same table shape as starter-base/coord/schema/outbox.up.sql and
// irovee/app/harness/schema.sql; no functions, procedures, or triggers are
// declared. An empty schema defaults to canonical base.
func OutboxSchemaSQL(schema string) (string, error) {
	s, err := normalizeSchema(schema)
	if err != nil {
		return "", err
	}
	table := s + ".outbox"
	dispatchIndex := "idx_" + s + "_outbox_dispatch"
	typeIndex := "idx_" + s + "_outbox_type"
	if s == DefaultOutboxSchema {
		dispatchIndex = "idx_base_outbox_dispatch"
		typeIndex = "idx_base_outbox_type"
	}
	return fmt.Sprintf(`-- Canonical shared outbox for cross-module events (mirrors
-- starter-base/coord/schema/outbox.up.sql; no routines or triggers).
CREATE TABLE IF NOT EXISTS %s (
  id               uuid PRIMARY KEY,
  schema           text NOT NULL,
  aggregate        text NOT NULL,
  type             text NOT NULL,
  payload          jsonb NOT NULL,
  idempotency_key  text NOT NULL UNIQUE,
  status           text NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending','claimed','done','failed')),
  created_at       timestamptz NOT NULL DEFAULT now(),
  claimed_at       timestamptz NULL
);

CREATE INDEX IF NOT EXISTS %s
  ON %s (status, created_at);
CREATE INDEX IF NOT EXISTS %s
  ON %s (type, status);
`, table, dispatchIndex, table, typeIndex, table), nil
}

// EnsureSchema creates the outbox schema if needed and applies the canonical
// outbox DDL. Pass an active transaction/pool Execer. It is idempotent and
// safe to call on every boot or test setup.
func EnsureSchema(ctx context.Context, ex Execer, schema string) error {
	if ex == nil {
		return errors.New("evidence: ensure outbox schema requires an execer")
	}
	s, err := normalizeSchema(schema)
	if err != nil {
		return err
	}
	ddl, err := OutboxSchemaSQL(s)
	if err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+s); err != nil {
		return fmt.Errorf("evidence: create schema %s: %w", s, err)
	}
	if _, err := ex.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("evidence: apply %s outbox schema: %w", s, err)
	}
	return nil
}
