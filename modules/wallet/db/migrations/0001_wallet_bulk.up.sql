-- Pilot OSS DDL for wallet: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS wallet;

CREATE TABLE IF NOT EXISTS wallet.accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  available_minor bigint NOT NULL DEFAULT 0,
  currency varchar(3) NOT NULL,
  held_minor bigint NOT NULL DEFAULT 0,
  metadata_json jsonb,
  program_id uuid NOT NULL,
  row_version integer NOT NULL DEFAULT 1,
  status varchar(32) NOT NULL DEFAULT 'active',
  subject_ref varchar(160) NOT NULL,
  subject_type varchar(50) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'frozen', 'closed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_wallet_accounts_program_id_tenant_id ON wallet.accounts (program_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_accounts_tenant ON wallet.accounts (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_account_subject_program ON wallet.accounts (tenant_id, program_id, subject_type, subject_ref) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_accounts_id_tenant ON wallet.accounts (id, tenant_id);

CREATE TABLE IF NOT EXISTS wallet.credit_lots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  expires_at timestamptz NOT NULL,
  original_minor bigint NOT NULL,
  remaining_minor bigint NOT NULL,
  row_version integer NOT NULL DEFAULT 1,
  source_ref varchar(180) NOT NULL,
  source_type varchar(80) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  locked_until timestamptz,
  CHECK (status IN ('active', 'exhausted', 'expired', 'reversed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_wallet_credit_lots_account_id_tenant_id ON wallet.credit_lots (account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_credit_lots_tenant ON wallet.credit_lots (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_credit_lots_id_tenant ON wallet.credit_lots (id, tenant_id);

CREATE TABLE IF NOT EXISTS wallet.entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id uuid NOT NULL,
  amount_minor bigint NOT NULL,
  direction varchar(16) NOT NULL,
  entry_role varchar(32) NOT NULL,
  ledger_account_ref varchar(200) NOT NULL,
  occurred_at timestamptz NOT NULL,
  reversal_of_id uuid,
  transaction_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (direction IN ('debit', 'credit')),
  CHECK (entry_role IN ('program_funding', 'wallet_liability', 'merchant_settlement', 'program_breakage')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_wallet_entries_account_id_tenant_id ON wallet.entries (account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_entries_reversal_of_id_tenant_id ON wallet.entries (reversal_of_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_entries_tenant ON wallet.entries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_entries_transaction_id_tenant_id ON wallet.entries (transaction_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_entries_id_tenant ON wallet.entries (id, tenant_id);

CREATE TABLE IF NOT EXISTS wallet.holds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id uuid NOT NULL,
  amount_minor bigint NOT NULL,
  captured_minor bigint NOT NULL DEFAULT 0,
  currency varchar(3) NOT NULL,
  expires_at timestamptz NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  released_minor bigint NOT NULL DEFAULT 0,
  request_digest varchar(64) NOT NULL,
  row_version integer NOT NULL DEFAULT 1,
  source_ref varchar(180) NOT NULL,
  source_type varchar(80) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'authorized',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('authorized', 'partially_captured', 'captured', 'released', 'expired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_wallet_holds_account_id_tenant_id ON wallet.holds (account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_holds_tenant ON wallet.holds (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_holds_id_tenant ON wallet.holds (id, tenant_id);

CREATE TABLE IF NOT EXISTS wallet.hold_allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount_minor bigint NOT NULL,
  captured_minor bigint NOT NULL DEFAULT 0,
  credit_lot_id uuid NOT NULL,
  hold_id uuid NOT NULL,
  released_minor bigint NOT NULL DEFAULT 0,
  reversed_minor bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_wallet_hold_allocations_credit_lot_id_tenant_id ON wallet.hold_allocations (credit_lot_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_hold_allocations_hold_id_tenant_id ON wallet.hold_allocations (hold_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_hold_allocations_tenant ON wallet.hold_allocations (tenant_id);

CREATE TABLE IF NOT EXISTS wallet.programs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  currency varchar(3) NOT NULL,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'suspended', 'archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_wallet_programs_code ON wallet.programs (code);
CREATE INDEX IF NOT EXISTS idx_wallet_programs_tenant ON wallet.programs (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_programs_id_tenant ON wallet.programs (id, tenant_id);

CREATE TABLE IF NOT EXISTS wallet.transactions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id uuid NOT NULL,
  amount_minor bigint NOT NULL,
  authorization_ref varchar(36),
  currency varchar(3) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  metadata_json jsonb,
  posted_at timestamptz,
  request_digest varchar(64) NOT NULL,
  reversal_of_id uuid,
  source_ref varchar(180) NOT NULL,
  source_type varchar(80) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'pending',
  type varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('pending', 'posted', 'failed', 'reversed')),
  CHECK (type IN ('credit', 'authorize', 'capture', 'release', 'reverse', 'expire', 'adjust')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_wallet_transactions_account_id_tenant_id ON wallet.transactions (account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_wallet_transactions_tenant ON wallet.transactions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_transaction_key ON wallet.transactions (tenant_id, type, idempotency_key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_transaction_source ON wallet.transactions (tenant_id, type, source_type, source_ref) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wallet_transactions_id_tenant ON wallet.transactions (id, tenant_id);

CREATE TABLE IF NOT EXISTS wallet.outbox_terminal_failures (
  id uuid PRIMARY KEY,
  module_name text NOT NULL,
  tenant_id uuid NOT NULL,
  outbox_id text NOT NULL,
  event_id text NOT NULL,
  event_type text NOT NULL,
  event_version integer NOT NULL CHECK (event_version > 0),
  aggregate_id text NOT NULL DEFAULT '',
  attempt integer NOT NULL CHECK (attempt > 0),
  error_digest char(64) NOT NULL CHECK (error_digest ~ '^[0-9a-f]{64}$'),
  failed_at timestamptz NOT NULL,
  reconciliation_event_id text NOT NULL,
  CONSTRAINT uq_wallet_outbox_terminal_failures_module_name_outbox_id UNIQUE (module_name, outbox_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_tenant ON wallet.outbox_terminal_failures (tenant_id, failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_failed_at ON wallet.outbox_terminal_failures (failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_created_at ON wallet.outbox_terminal_failures (created_at, id);

CREATE TABLE IF NOT EXISTS wallet.retention_rule_manifests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL CHECK (module_name ~ '^[a-z][a-z0-9_]{0,62}$'),
  manifest_version text NOT NULL CHECK (manifest_version = 'base.retention.manifest/v1'),
  manifest_digest char(64) NOT NULL CHECK (manifest_digest ~ '^[0-9a-f]{64}$'),
  manifest_json jsonb NOT NULL CHECK (jsonb_typeof(manifest_json) = 'object'),
  execution_enabled boolean NOT NULL DEFAULT false CHECK (execution_enabled = false),
  CONSTRAINT uq_wallet_retention_rule_manifests_legacy_key UNIQUE (tenant_id, module_name, manifest_digest),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_manifests_tenant ON wallet.retention_rule_manifests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_manifests_created_at ON wallet.retention_rule_manifests (created_at);

CREATE TABLE IF NOT EXISTS wallet.retention_event_contract_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  selector_key text NOT NULL CHECK (selector_key ~ '^[a-z][a-z0-9_]{0,62}$'),
  selector_digest char(64) NOT NULL CHECK (selector_digest ~ '^[0-9a-f]{64}$'),
  table_name text NOT NULL CHECK (table_name IN('event_outbox','event_inbox')),
  event_type text NOT NULL CHECK (event_type ~ '^[a-z][a-z0-9_.-]{0,126}$'),
  event_version integer NOT NULL CHECK (event_version>0),
  retention_class text NOT NULL CHECK (retention_class ~ '^[a-z][a-z0-9_]{0,62}$'),
  CONSTRAINT uq_wallet_retention_event_contract_rules_event_type_event_version_manifest_digest_module_name_table_name_tenant_id UNIQUE (tenant_id, module_name, manifest_digest, table_name, event_type, event_version),
  CONSTRAINT uq_wallet_retention_event_contract_rules_legacy_key UNIQUE (tenant_id, module_name, manifest_digest, selector_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant_contract ON wallet.retention_event_contract_rules (tenant_id, table_name, event_type, event_version, selector_key);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant_manifest ON wallet.retention_event_contract_rules (tenant_id, module_name, manifest_digest);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant ON wallet.retention_event_contract_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_rules_created_at ON wallet.retention_event_contract_rules (created_at);

CREATE TABLE IF NOT EXISTS wallet.retention_legal_holds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  evidence_id text NOT NULL,
  mode text NOT NULL CHECK (mode='RETAIN_WHOLE_BATCH'),
  active boolean NOT NULL DEFAULT true CHECK (active=true),
  CONSTRAINT uq_wallet_retention_legal_holds_legacy_key UNIQUE (tenant_id, module_name, manifest_digest, evidence_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_holds_tenant_manifest ON wallet.retention_legal_holds (tenant_id, module_name, manifest_digest, created_at);
CREATE INDEX IF NOT EXISTS idx_retention_holds_tenant ON wallet.retention_legal_holds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_holds_created_at ON wallet.retention_legal_holds (created_at);

CREATE TABLE IF NOT EXISTS wallet.retention_dry_run_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  plan_id text NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  command_digest char(64) NOT NULL CHECK (command_digest ~ '^[0-9a-f]{64}$'),
  cutoff timestamptz NOT NULL,
  legal_hold_mode text NOT NULL CHECK (legal_hold_mode IN('NONE','RETAIN_WHOLE_BATCH')),
  legal_hold_evidence_id text NOT NULL DEFAULT '',
  selector_counts_json jsonb NOT NULL CHECK (jsonb_typeof(selector_counts_json)='array'),
  total_matching_rows bigint NOT NULL CHECK (total_matching_rows>=0),
  status text NOT NULL CHECK (status='DRY_RUN_ONLY_DESTRUCTIVE_EXECUTION_DISABLED'),
  execution_enabled boolean NOT NULL DEFAULT false CHECK (execution_enabled=false),
  receipt_digest char(64) NOT NULL CHECK (receipt_digest ~ '^[0-9a-f]{64}$'),
  planned_at timestamptz NOT NULL,
  CONSTRAINT uq_wallet_retention_dry_run_receipts_receipt_digest_tenant_id UNIQUE (tenant_id, receipt_digest),
  CONSTRAINT uq_wallet_retention_dry_run_receipts_legacy_key UNIQUE (tenant_id, plan_id),
  CHECK((legal_hold_mode='NONE' AND legal_hold_evidence_id='') OR (legal_hold_mode='RETAIN_WHOLE_BATCH' AND legal_hold_evidence_id<>'')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_receipts_tenant_manifest ON wallet.retention_dry_run_receipts (tenant_id, module_name, manifest_digest, planned_at, plan_id);
CREATE INDEX IF NOT EXISTS idx_retention_receipts_tenant ON wallet.retention_dry_run_receipts (tenant_id);
