-- Durable runtime auxiliaries for multi-replica Auth serving and the EE
-- evidence outbox worker. Application-owned SQL only: no functions,
-- procedures, triggers, or event triggers.
--
-- auth.outbox_attempts holds per-outbox-row transient attempt receipts and
-- backoff metadata for the optional Postgres-backed outbox AttemptStore.
-- Terminal rows are reset by the dispatcher; stale historical rows can be
-- removed by ops with the store's cleanup method or a bounded DELETE.
--
-- auth.rate_limit_buckets holds the optional Postgres-backed shared public
-- auth rate limiter state keyed by tenant scope, route, and SHA-256 key hash.
-- expires_at drives opportunistic and explicit TTL cleanup.
CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE IF NOT EXISTS auth.outbox_attempts (
  outbox_event_id   uuid PRIMARY KEY,
  attempt_count     integer NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
  next_eligible_at  timestamptz NULL,
  last_attempt_at   timestamptz NULL,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_auth_outbox_attempts_next_eligible
  ON auth.outbox_attempts (next_eligible_at)
  WHERE next_eligible_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_auth_outbox_attempts_updated_at
  ON auth.outbox_attempts (updated_at);

CREATE TABLE IF NOT EXISTS auth.rate_limit_buckets (
  -- The nil UUID is the unscoped/global partition for pre-authentication
  -- public routes; tenant-scoped callers pass their tenant UUID explicitly.
  tenant_id      uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000'::uuid,
  route          text NOT NULL,
  key_hash       character(64) NOT NULL,
  algorithm      text NOT NULL CHECK (algorithm IN ('token_bucket', 'sliding_window')),
  limit_value    integer NOT NULL CHECK (limit_value > 0),
  burst          integer NOT NULL CHECK (burst >= 0),
  window_micros  bigint NOT NULL CHECK (window_micros > 0),
  tokens         double precision NOT NULL DEFAULT 0,
  last_refill    timestamptz NOT NULL,
  events         timestamptz[] NOT NULL DEFAULT '{}'::timestamptz[],
  last_seen      timestamptz NOT NULL,
  expires_at     timestamptz NOT NULL,
  updated_at     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, route, key_hash),
  CHECK (key_hash ~ '^[0-9a-f]{64}$')
);

CREATE INDEX IF NOT EXISTS idx_auth_rate_limit_buckets_expires_at
  ON auth.rate_limit_buckets (expires_at);
