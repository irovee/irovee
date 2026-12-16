-- Pilot OSS DDL for payment: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS payment;

CREATE TABLE IF NOT EXISTS payment.providers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  display_name varchar(200) NOT NULL,
  status varchar(40) NOT NULL,
  capabilities jsonb NOT NULL DEFAULT '[]'::jsonb,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
  -- folded unique index uniq_payment_providers_code into constraint uq_payment_providers_code
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_payment_providers_code') THEN ALTER TABLE payment.providers ADD CONSTRAINT uq_payment_providers_code UNIQUE (code); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_payment_providers_tenant_id ON payment.providers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_providers_created_at ON payment.providers (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_providers_updated_at ON payment.providers (updated_at);

CREATE TABLE IF NOT EXISTS payment.provider_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider_id varchar(36) NOT NULL,
  provider_code varchar(80) NOT NULL,
  provider_account_code varchar(120) NOT NULL,
  display_name varchar(200) NOT NULL,
  status varchar(40) NOT NULL,
  enabled boolean NOT NULL DEFAULT TRUE,
  capabilities jsonb NOT NULL DEFAULT '[]'::jsonb,
  secret_ref varchar(300),
  webhook_secret_ref varchar(300),
  merchant_mode varchar(40) NOT NULL DEFAULT 'tenant_direct',
  beneficiary_ref varchar(180),
  connected_account_ref varchar(180),
  CHECK (merchant_mode IN ('tenant_direct', 'platform_merchant')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_provider_accounts_tenant_account_code ON payment.provider_accounts (tenant_id, provider_account_code);
CREATE INDEX IF NOT EXISTS idx_payment_provider_accounts_tenant_id ON payment.provider_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_provider_accounts_provider_id ON payment.provider_accounts (provider_id);
CREATE INDEX IF NOT EXISTS idx_payment_provider_accounts_created_at ON payment.provider_accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_provider_accounts_updated_at ON payment.provider_accounts (updated_at);
CREATE INDEX IF NOT EXISTS idx_payment_provider_accounts_tenant_merchant_mode ON payment.provider_accounts (tenant_id, merchant_mode, enabled);

CREATE TABLE IF NOT EXISTS payment.methods (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  owner_module varchar(80) NOT NULL,
  owner_type varchar(80) NOT NULL,
  owner_id varchar(120) NOT NULL,
  type varchar(40) NOT NULL,
  status varchar(40) NOT NULL,
  label varchar(200),
  provider_method_ref varchar(180),
  mandate_ref varchar(180),
  reusable boolean NOT NULL DEFAULT FALSE,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_methods_tenant_id ON payment.methods (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_methods_owner ON payment.methods (tenant_id, owner_module, owner_type, owner_id);
CREATE INDEX IF NOT EXISTS idx_payment_methods_created_at ON payment.methods (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_methods_updated_at ON payment.methods (updated_at);
CREATE INDEX IF NOT EXISTS idx_payment_methods_tenant_mandate_ref ON payment.methods (tenant_id, mandate_ref) WHERE mandate_ref IS NOT NULL;

CREATE TABLE IF NOT EXISTS payment.intents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  owner_module varchar(80) NOT NULL,
  owner_type varchar(80) NOT NULL,
  owner_id varchar(120) NOT NULL,
  status varchar(40) NOT NULL,
  amount_minor bigint NOT NULL,
  currency varchar(3) NOT NULL,
  provider_account_code varchar(120),
  payment_id varchar(36),
  purpose varchar(120) NOT NULL DEFAULT 'payment',
  merchant_mode varchar(40) NOT NULL DEFAULT 'tenant_direct',
  billing_customer_ref varchar(120),
  beneficiary_ref varchar(180),
  mandate_ref varchar(180),
  platform_fee_minor bigint NOT NULL DEFAULT 0,
  command_id uuid,
  owner_version bigint NOT NULL DEFAULT 1 CHECK (owner_version > 0),
  currency_exponent smallint NOT NULL DEFAULT 2 CHECK (currency_exponent BETWEEN 0 AND 4),
  capture_policy varchar(32) NOT NULL DEFAULT 'immediate' CHECK (capture_policy IN ('immediate','on_fulfilment')),
  billing_account_ref varchar(180),
  CHECK (merchant_mode IN ('tenant_direct', 'platform_merchant')),
  CHECK (platform_fee_minor >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_intents_tenant_owner ON payment.intents (tenant_id, owner_module, owner_type, owner_id);
CREATE INDEX IF NOT EXISTS idx_payment_intents_tenant_status_created_at ON payment.intents (tenant_id, status, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_intents_created_at ON payment.intents (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_intents_updated_at ON payment.intents (updated_at);
CREATE INDEX IF NOT EXISTS idx_payment_intents_tenant_id ON payment.intents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_intents_tenant_billing_customer_created_at ON payment.intents (tenant_id, billing_customer_ref, created_at, id) WHERE billing_customer_ref IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_intents_tenant_command ON payment.intents (tenant_id, command_id) WHERE command_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS payment.payments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  intent_id varchar(36),
  provider_account_id varchar(36),
  provider_account_code varchar(120) NOT NULL,
  provider_payment_id varchar(180),
  status varchar(40) NOT NULL,
  amount_minor bigint NOT NULL,
  currency varchar(3) NOT NULL,
  captured_amount_minor bigint NOT NULL DEFAULT 0,
  refunded_amount_minor bigint NOT NULL DEFAULT 0,
  provider_correlation_id varchar(180),
  provider_order_id varchar(180),
  CHECK (
        (provider_account_code = 'cash_manual' AND provider_account_id IS NULL)
        OR (provider_account_code <> 'cash_manual' AND provider_account_id IS NOT NULL)
    ),
  CHECK (
        (provider_account_code IN ('cash_manual', 'bank_transfer_manual') AND provider_account_id IS NULL)
        OR (provider_account_code NOT IN ('cash_manual', 'bank_transfer_manual') AND provider_account_id IS NOT NULL)
    ),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payments_tenant_provider_account_provider_payment_id ON payment.payments (tenant_id, provider_account_id, provider_payment_id) WHERE provider_payment_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_payments_tenant_status_created_at ON payment.payments (tenant_id, status, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payments_tenant_provider_account_created_at ON payment.payments (tenant_id, provider_account_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payments_created_at ON payment.payments (created_at);
CREATE INDEX IF NOT EXISTS idx_payments_updated_at ON payment.payments (updated_at);
CREATE INDEX IF NOT EXISTS idx_payments_tenant_id ON payment.payments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payments_tenant_provider_order_id ON payment.payments (tenant_id, provider_account_id, provider_order_id) WHERE provider_order_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS payment.webhook_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider_account_id varchar(36) NOT NULL,
  provider_account_code varchar(120) NOT NULL,
  provider_event_id varchar(180) NOT NULL,
  event_type varchar(120) NOT NULL,
  status varchar(40) NOT NULL,
  raw_payload_hash varchar(128) NOT NULL,
  redacted_payload jsonb,
  received_at timestamptz NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
  -- folded unique index uniq_payment_webhook_events_provider_account_event_id into constraint uq_payment_webhook_events_provider_account_id_provider_event_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_payment_webhook_events_provider_account_id_provider_event_id') THEN ALTER TABLE payment.webhook_events ADD CONSTRAINT uq_payment_webhook_events_provider_account_id_provider_event_id UNIQUE (provider_account_id, provider_event_id); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_payment_webhook_events_tenant_provider_status_received_at ON payment.webhook_events (tenant_id, provider_account_id, status, received_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_webhook_events_created_at ON payment.webhook_events (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_webhook_events_updated_at ON payment.webhook_events (updated_at);
CREATE INDEX IF NOT EXISTS idx_payment_webhook_events_tenant_id ON payment.webhook_events (tenant_id);

CREATE TABLE IF NOT EXISTS payment.refunds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  payment_id varchar(36) NOT NULL,
  provider_account_id varchar(36),
  provider_account_code varchar(120) NOT NULL,
  provider_refund_id varchar(180),
  status varchar(40) NOT NULL,
  amount_minor bigint NOT NULL,
  currency varchar(3) NOT NULL,
  reason varchar(300),
  provider_correlation_id varchar(180),
  CHECK (
        (provider_account_code = 'cash_manual' AND provider_account_id IS NULL)
        OR (provider_account_code <> 'cash_manual' AND provider_account_id IS NOT NULL)
    ),
  CHECK (
        (provider_account_code IN ('cash_manual', 'bank_transfer_manual') AND provider_account_id IS NULL)
        OR (provider_account_code NOT IN ('cash_manual', 'bank_transfer_manual') AND provider_account_id IS NOT NULL)
    ),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_refunds_tenant_provider_account_provider_refund_id ON payment.refunds (tenant_id, provider_account_id, provider_refund_id) WHERE provider_refund_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_payment_refunds_tenant_status_created_at ON payment.refunds (tenant_id, status, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_refunds_created_at ON payment.refunds (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_refunds_updated_at ON payment.refunds (updated_at);
CREATE INDEX IF NOT EXISTS idx_payment_refunds_tenant_id ON payment.refunds (tenant_id);

CREATE TABLE IF NOT EXISTS payment.reconciliation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider_account_id varchar(36) NOT NULL,
  provider_account_code varchar(120) NOT NULL,
  status varchar(40) NOT NULL,
  started_at timestamptz NOT NULL,
  completed_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_reconciliation_runs_tenant_id ON payment.reconciliation_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_reconciliation_runs_created_at ON payment.reconciliation_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_reconciliation_runs_updated_at ON payment.reconciliation_runs (updated_at);

CREATE TABLE IF NOT EXISTS payment.settlements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider_account_id varchar(36) NOT NULL,
  provider_account_code varchar(120) NOT NULL,
  provider_settlement_id varchar(180) NOT NULL,
  status varchar(40) NOT NULL,
  settled_at timestamptz NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_settlements_tenant_id ON payment.settlements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_settlements_created_at ON payment.settlements (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_settlements_updated_at ON payment.settlements (updated_at);

CREATE TABLE IF NOT EXISTS payment.settlement_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  settlement_id varchar(36) NOT NULL,
  payment_id varchar(36),
  refund_id varchar(36),
  amount_minor bigint NOT NULL,
  currency varchar(3) NOT NULL,
  match_status varchar(40) NOT NULL,
  provider_line_id varchar(180),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_lines_tenant_id ON payment.settlement_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_lines_settlement_id ON payment.settlement_lines (settlement_id);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_lines_created_at ON payment.settlement_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_lines_updated_at ON payment.settlement_lines (updated_at);

CREATE TABLE IF NOT EXISTS payment.ledger_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  source_type varchar(80) NOT NULL,
  source_id varchar(36) NOT NULL,
  entry_type varchar(80) NOT NULL,
  amount_minor bigint NOT NULL,
  currency varchar(3) NOT NULL,
  occurred_at timestamptz NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_ledger_entries_tenant_occurred_at ON payment.ledger_entries (tenant_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_ledger_entries_tenant_source ON payment.ledger_entries (tenant_id, source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_payment_ledger_entries_created_at ON payment.ledger_entries (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_ledger_entries_updated_at ON payment.ledger_entries (updated_at);
CREATE INDEX IF NOT EXISTS idx_payment_ledger_entries_tenant_id ON payment.ledger_entries (tenant_id);

CREATE TABLE IF NOT EXISTS payment.idempotency_keys (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_id varchar(120) NOT NULL,
  endpoint varchar(200) NOT NULL,
  idempotency_key varchar(200) NOT NULL,
  request_hash varchar(64) NOT NULL,
  status varchar(40) NOT NULL,
  response_body jsonb,
  recoverable_reason text,
  expires_at timestamptz NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_idempotency_keys_scope ON payment.idempotency_keys (tenant_id, actor_id, endpoint, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_payment_idempotency_keys_tenant_status_expires_at ON payment.idempotency_keys (tenant_id, status, expires_at);
CREATE INDEX IF NOT EXISTS idx_payment_idempotency_keys_created_at ON payment.idempotency_keys (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_idempotency_keys_updated_at ON payment.idempotency_keys (updated_at);
CREATE INDEX IF NOT EXISTS idx_payment_idempotency_keys_tenant_id ON payment.idempotency_keys (tenant_id);

CREATE TABLE IF NOT EXISTS payment.callback_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider_account_id uuid NOT NULL,
  provider_event_id varchar(180) NOT NULL,
  provider_event_type varchar(120) NOT NULL DEFAULT '',
  provider_event_version integer NOT NULL CHECK (provider_event_version > 0),
  payload_sha256 varchar(64) NOT NULL CHECK (payload_sha256 ~ '^[0-9a-f]{64}$'),
  payload_object_reference varchar(512),
  status varchar(24) NOT NULL CHECK (status IN ('reserved', 'processed', 'failed', 'dead_lettered')),
  attempt_count integer NOT NULL DEFAULT 1 CHECK (attempt_count > 0),
  occurred_at timestamptz NOT NULL,
  received_at timestamptz NOT NULL,
  processed_at timestamptz,
  failed_at timestamptz,
  next_retry_at timestamptz,
  last_failure_code varchar(120) NOT NULL DEFAULT '',
  diagnostics jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(diagnostics) = 'object'),
  CONSTRAINT uq_payment_callback_receipts_provider_account_id_provider_event_id UNIQUE (provider_account_id, provider_event_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_callback_receipts_retry ON payment.callback_receipts (status, next_retry_at, id) WHERE status = 'failed';
CREATE INDEX IF NOT EXISTS idx_payment_callback_receipts_tenant_received ON payment.callback_receipts (tenant_id, received_at, id);

CREATE TABLE IF NOT EXISTS payment.authorizations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  payment_intent_id uuid NOT NULL,
  payment_id uuid NOT NULL,
  payment_method_ref varchar(300) NOT NULL,
  provider_account_id uuid NOT NULL,
  provider_operation_ref varchar(240),
  status varchar(32) NOT NULL CHECK (status IN ('succeeded','requires_action','failed','unknown','voided')),
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  currency_code varchar(3) NOT NULL,
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  action_type varchar(64),
  action_ref varchar(500),
  expires_at timestamptz,
  resolution_deadline timestamptz,
  created_by uuid NOT NULL,
  CONSTRAINT uq_payment_authorizations_command_id_tenant_id UNIQUE (tenant_id, command_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_authorizations_intent ON payment.authorizations (tenant_id, payment_intent_id, created_at);
CREATE INDEX IF NOT EXISTS idx_payment_authorizations_tenant_created ON payment.authorizations (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_authorizations_created_at ON payment.authorizations (created_at);

CREATE TABLE IF NOT EXISTS payment.captures (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  payment_intent_id uuid NOT NULL,
  payment_id uuid NOT NULL,
  authorization_id uuid NOT NULL,
  provider_operation_ref varchar(240),
  status varchar(24) NOT NULL CHECK (status IN ('succeeded','failed','unknown')),
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  currency_code varchar(3) NOT NULL,
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  receivable_targets jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(receivable_targets)='array'),
  resolution_deadline timestamptz,
  captured_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_payment_captures_command_id_tenant_id UNIQUE (tenant_id, command_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_captures_authorization ON payment.captures (tenant_id, authorization_id, captured_at);
CREATE INDEX IF NOT EXISTS idx_payment_captures_tenant_captured ON payment.captures (tenant_id, captured_at, id);

CREATE TABLE IF NOT EXISTS payment.voids (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  authorization_id uuid NOT NULL,
  payment_id uuid NOT NULL,
  provider_operation_ref varchar(240),
  status varchar(24) NOT NULL CHECK (status IN ('succeeded','failed','unknown')),
  reason_code varchar(120) NOT NULL,
  voided_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_payment_voids_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_payment_voids_authorization_id_tenant_id UNIQUE (tenant_id, authorization_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_voids_tenant_voided ON payment.voids (tenant_id, voided_at, id);

CREATE TABLE IF NOT EXISTS payment.refund_operations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  payment_id uuid NOT NULL,
  capture_id uuid NOT NULL,
  provider_operation_ref varchar(240),
  status varchar(24) NOT NULL CHECK (status IN ('succeeded','failed','unknown')),
  reason_code varchar(120) NOT NULL,
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  currency_code varchar(3) NOT NULL,
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  allocation_reversals jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(allocation_reversals)='array'),
  resolution_deadline timestamptz,
  refunded_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_payment_refund_operations_command_id_tenant_id UNIQUE (tenant_id, command_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_refund_operations_capture ON payment.refund_operations (tenant_id, capture_id, refunded_at);
CREATE INDEX IF NOT EXISTS idx_payment_refund_operations_tenant_refunded ON payment.refund_operations (tenant_id, refunded_at, id);

CREATE TABLE IF NOT EXISTS payment.unknown_outcomes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  operation_type varchar(32) NOT NULL CHECK (operation_type IN ('authorization','capture','refund')),
  operation_id uuid NOT NULL,
  provider_operation_ref varchar(240) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('pending','resolved','expired')),
  resolution_deadline timestamptz NOT NULL,
  resolved_outcome varchar(24),
  resolved_at timestamptz,
  resolution_actor_id uuid,
  recovery_version bigint NOT NULL DEFAULT 1 CHECK (recovery_version > 0),
  recovery_command_id uuid,
  recovery_reason text,
  source_evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(source_evidence_refs)='array'),
  recovery_request_digest char(64),
  result_digest char(64),
  recovery_event_id uuid,
  recovery_audit_event_id uuid,
  CONSTRAINT uq_payment_unknown_outcomes_operation_id_operation_type_tenant_id UNIQUE (tenant_id, operation_type, operation_id),
  CHECK(operation_type IN ('authorization','capture','void','refund')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_unknown_outcomes_pending ON payment.unknown_outcomes (status, resolution_deadline) WHERE status='pending';
CREATE INDEX IF NOT EXISTS idx_payment_unknown_outcomes_tenant_created ON payment.unknown_outcomes (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_unknown_outcomes_created_at ON payment.unknown_outcomes (created_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_unknown_recovery_command ON payment.unknown_outcomes (tenant_id, recovery_command_id) WHERE recovery_command_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS payment.disputes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  payment_id uuid NOT NULL,
  provider_dispute_ref varchar(240) NOT NULL,
  dispute_type varchar(64) NOT NULL,
  status varchar(32) NOT NULL,
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  currency_code varchar(3) NOT NULL,
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  created_by uuid NOT NULL,
  CONSTRAINT uq_payment_disputes_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_payment_disputes_provider_dispute_ref_tenant_id UNIQUE (tenant_id, provider_dispute_ref),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_disputes_tenant_created ON payment.disputes (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_disputes_created_at ON payment.disputes (created_at);

CREATE TABLE IF NOT EXISTS payment.settlement_evidence (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  provider_account_ref varchar(180) NOT NULL,
  window_start timestamptz NOT NULL,
  window_end timestamptz NOT NULL CHECK (window_end>window_start),
  record_count bigint NOT NULL CHECK (record_count>=0),
  result_digest varchar(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  status varchar(24) NOT NULL CHECK (status='reconciled'),
  reconciled_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_payment_settlement_evidence_command_id_tenant_id UNIQUE (tenant_id, command_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_evidence_tenant_reconciled ON payment.settlement_evidence (tenant_id, reconciled_at, id);

CREATE TABLE IF NOT EXISTS payment.reconciliation_failures (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  operation_type varchar(64) NOT NULL,
  operation_id uuid NOT NULL,
  failed_step varchar(120) NOT NULL,
  reason_code varchar(120) NOT NULL,
  attempt_count integer NOT NULL CHECK (attempt_count>0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_reconciliation_failures_tenant_created ON payment.reconciliation_failures (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_reconciliation_failures_created_at ON payment.reconciliation_failures (created_at);

CREATE TABLE IF NOT EXISTS payment.operation_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  event_type varchar(160) NOT NULL,
  event_version integer NOT NULL CHECK (event_version>0),
  aggregate_id uuid NOT NULL,
  envelope_json jsonb NOT NULL CHECK (jsonb_typeof(envelope_json)='object'),
  event_digest varchar(64) NOT NULL CHECK (event_digest ~ '^[0-9a-f]{64}$'),
  occurred_at timestamptz NOT NULL,
  actor_id uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_operation_events_aggregate ON payment.operation_events (tenant_id, aggregate_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_payment_operation_events_tenant_occurred ON payment.operation_events (tenant_id, occurred_at, id);

CREATE TABLE IF NOT EXISTS payment.settlement_batches (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  provider_account_ref varchar(180) NOT NULL,
  provider_settlement_ref varchar(240) NOT NULL,
  window_start timestamptz NOT NULL,
  window_end timestamptz NOT NULL CHECK (window_end>window_start),
  settled_at timestamptz NOT NULL,
  currency_code varchar(3) NOT NULL CHECK (currency_code=upper(currency_code)),
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  gross_minor bigint NOT NULL CHECK (gross_minor>0),
  fee_minor bigint NOT NULL CHECK (fee_minor>=0),
  refund_minor bigint NOT NULL CHECK (refund_minor>=0),
  net_minor bigint NOT NULL CHECK (net_minor>=0),
  record_count bigint NOT NULL CHECK (record_count>0),
  result_digest varchar(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  source_digest varchar(64) NOT NULL CHECK (source_digest ~ '^[0-9a-f]{64}$'),
  status varchar(24) NOT NULL CHECK (status='reconciled'),
  attempt_count integer NOT NULL CHECK (attempt_count>0),
  created_by uuid NOT NULL,
  CONSTRAINT uq_payment_settlement_batches_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_payment_settlement_batches_provider_account_ref_provider_settlement_ref_tenant_id UNIQUE (tenant_id, provider_account_ref, provider_settlement_ref),
  CHECK(gross_minor-fee_minor-refund_minor=net_minor),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_batches_tenant_settled ON payment.settlement_batches (tenant_id, settled_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_batches_settled_at ON payment.settlement_batches (settled_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_batches_created_at ON payment.settlement_batches (created_at, id);

CREATE TABLE IF NOT EXISTS payment.settlement_batch_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  settlement_id uuid NOT NULL,
  provider_line_ref varchar(240) NOT NULL,
  line_type varchar(24) NOT NULL CHECK (line_type IN ('capture','refund','fee')),
  provider_operation_ref varchar(240) NOT NULL,
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  source_digest varchar(64) NOT NULL CHECK (source_digest ~ '^[0-9a-f]{64}$'),
  CONSTRAINT uq_payment_settlement_batch_lines_provider_line_ref_tenant_id UNIQUE (tenant_id, provider_line_ref),
  CONSTRAINT uq_payment_settlement_batch_lines_id_settlement_id UNIQUE (settlement_id, id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_batch_lines_settlement ON payment.settlement_batch_lines (settlement_id, id);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_batch_lines_tenant_settlement ON payment.settlement_batch_lines (tenant_id, settlement_id, id);
CREATE INDEX IF NOT EXISTS idx_payment_settlement_batch_lines_created_at ON payment.settlement_batch_lines (created_at, id);

CREATE TABLE IF NOT EXISTS payment.storefront_actions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  intent_id uuid NOT NULL,
  session_ref varchar(200) NOT NULL,
  actor_ref varchar(200) NOT NULL DEFAULT '',
  customer_ref varchar(200) NOT NULL DEFAULT '',
  method_token_ref varchar(200) NOT NULL,
  resume_token_digest char(64) NOT NULL CHECK (resume_token_digest='' OR resume_token_digest~'^[0-9a-f]{64}$'),
  kind varchar(24) NOT NULL CHECK (kind IN ('none','redirect','sdk_token','sca_challenge','waiting','completed','failed')),
  state varchar(40) NOT NULL,
  failure_code varchar(80) NOT NULL DEFAULT '',
  provider_display_name varchar(120) NOT NULL DEFAULT '',
  version bigint NOT NULL CHECK (version>0),
  expires_at timestamptz NOT NULL,
  CONSTRAINT uq_payment_storefront_actions_intent_id_session_ref_tenant_id UNIQUE (tenant_id, intent_id, session_ref),
  CONSTRAINT uq_payment_storefront_actions_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_storefront_actions_tenant_updated ON payment.storefront_actions (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_storefront_actions_created ON payment.storefront_actions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_storefront_actions_updated ON payment.storefront_actions (updated_at, id);

CREATE TABLE IF NOT EXISTS payment.storefront_action_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  action_id uuid NOT NULL,
  session_ref varchar(200) NOT NULL,
  request_digest char(64) NOT NULL CHECK (request_digest~'^[0-9a-f]{64}$'),
  kind varchar(16) NOT NULL CHECK (kind IN ('select','resume')),
  response_json jsonb NOT NULL,
  CONSTRAINT uq_payment_storefront_action_commands_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_storefront_commands_tenant_created ON payment.storefront_action_commands (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_payment_storefront_commands_action_fk ON payment.storefront_action_commands (action_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_storefront_commands_created ON payment.storefront_action_commands (created_at, id);

CREATE TABLE IF NOT EXISTS payment.payouts (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  idempotency_key varchar(128) NOT NULL,
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  currency varchar(3) NOT NULL DEFAULT 'INR',
  destination_kind varchar(16) NOT NULL CHECK (destination_kind IN ('bank_account', 'upi')),
  ifsc varchar(11),
  destination_token varchar(255) NOT NULL,
  display_hint varchar(64) NOT NULL,
  commission_bps integer NOT NULL DEFAULT 10 CHECK (commission_bps >= 0),
  commission_minor bigint NOT NULL DEFAULT 0 CHECK (commission_minor >= 0),
  status varchar(24) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'submitted', 'confirmed', 'failed')),
  provider_code varchar(64) NOT NULL DEFAULT '',
  provider_ref varchar(255) NOT NULL DEFAULT '',
  funding_ref varchar(128) NOT NULL DEFAULT '',
  error_code varchar(128) NOT NULL DEFAULT '',
  CONSTRAINT uq_payment_payouts_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_payouts_tenant_status ON payment.payouts (tenant_id, status, created_at);

CREATE TABLE IF NOT EXISTS payment.card_tokens (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  idempotency_key varchar(128) NOT NULL,
  provider_code varchar(64) NOT NULL DEFAULT '',
  provider_token varchar(255) NOT NULL,
  last4 char(4) NOT NULL,
  network varchar(16) NOT NULL DEFAULT '',
  expiry_month smallint NOT NULL DEFAULT 0,
  expiry_year smallint NOT NULL DEFAULT 0,
  holder_name varchar(160) NOT NULL DEFAULT '',
  consent_ref varchar(128) NOT NULL DEFAULT '',
  status varchar(24) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'suspended')),
  verified_method varchar(24) NOT NULL DEFAULT '',
  verified_at timestamptz,
  CONSTRAINT uq_payment_card_tokens_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_payment_card_tokens_provider_token_tenant_id UNIQUE (tenant_id, provider_token),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_card_tokens_tenant_status ON payment.card_tokens (tenant_id, status, created_at);

CREATE TABLE IF NOT EXISTS payment.card_policies (
  id uuid PRIMARY KEY,
  tenant_id varchar(36),
  mode varchar(24) NOT NULL DEFAULT 'any_card' CHECK (mode IN ('any_card', 'verified_only')),
  allowed_methods text NOT NULL DEFAULT '["threeds_bound","micro_auth","name_match"]',
  default_method varchar(24) NOT NULL DEFAULT 'threeds_bound',
  strict_name_match boolean NOT NULL DEFAULT TRUE,
  CONSTRAINT uq_payment_card_policies_legacy_key UNIQUE (tenant_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
