-- Pilot OSS DDL for accounting: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS accounting;

CREATE TABLE IF NOT EXISTS accounting.chart_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_chart_accounts_code ON accounting.chart_accounts (code);
CREATE INDEX IF NOT EXISTS idx_accounting_chart_accounts_created_at ON accounting.chart_accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_chart_accounts_deleted_at ON accounting.chart_accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_chart_accounts_status ON accounting.chart_accounts (status);
CREATE INDEX IF NOT EXISTS idx_accounting_chart_accounts_tenant ON accounting.chart_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_chart_accounts_tenant_id ON accounting.chart_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_chart_accounts_updated_at ON accounting.chart_accounts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_chart_accounts_tenant_id ON accounting.chart_accounts (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.fiscal_periods (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  effective_at timestamptz,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_fiscal_periods_code ON accounting.fiscal_periods (code);
CREATE INDEX IF NOT EXISTS idx_accounting_fiscal_periods_created_at ON accounting.fiscal_periods (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_fiscal_periods_deleted_at ON accounting.fiscal_periods (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_fiscal_periods_effective_at ON accounting.fiscal_periods (effective_at);
CREATE INDEX IF NOT EXISTS idx_accounting_fiscal_periods_status ON accounting.fiscal_periods (status);
CREATE INDEX IF NOT EXISTS idx_accounting_fiscal_periods_tenant ON accounting.fiscal_periods (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_fiscal_periods_tenant_id ON accounting.fiscal_periods (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_fiscal_periods_updated_at ON accounting.fiscal_periods (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_fiscal_periods_tenant_id ON accounting.fiscal_periods (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.journal_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_entries_code ON accounting.journal_entries (code);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_entries_created_at ON accounting.journal_entries (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_entries_deleted_at ON accounting.journal_entries (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_entries_status ON accounting.journal_entries (status);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_entries_tenant ON accounting.journal_entries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_entries_tenant_id ON accounting.journal_entries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_entries_updated_at ON accounting.journal_entries (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_journal_entries_tenant_id ON accounting.journal_entries (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.ledgers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_ledgers_code ON accounting.ledgers (code);
CREATE INDEX IF NOT EXISTS idx_accounting_ledgers_created_at ON accounting.ledgers (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_ledgers_deleted_at ON accounting.ledgers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_ledgers_status ON accounting.ledgers (status);
CREATE INDEX IF NOT EXISTS idx_accounting_ledgers_tenant ON accounting.ledgers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_ledgers_tenant_id ON accounting.ledgers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_ledgers_updated_at ON accounting.ledgers (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_ledgers_tenant_id ON accounting.ledgers (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_type varchar(24) NOT NULL,
  accounting_book_id text NOT NULL,
  allow_manual_posting boolean NOT NULL DEFAULT true,
  code varchar(40) NOT NULL,
  control_type varchar(24) NOT NULL DEFAULT 'none',
  name varchar(200) NOT NULL,
  normal_balance varchar(12) NOT NULL,
  parent_account_id text,
  status varchar(20) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (account_type IN ('asset', 'liability', 'equity', 'revenue', 'expense')),
  CHECK (control_type IN ('none', 'receivable', 'payable', 'cash', 'tax', 'asset', 'payroll')),
  CHECK (normal_balance IN ('debit', 'credit')),
  CHECK (status IN ('draft', 'active', 'blocked', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_account_type ON accounting.accounts (account_type);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_accounting_book_id ON accounting.accounts (accounting_book_id);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_code ON accounting.accounts (code);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_control_type ON accounting.accounts (control_type);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_created_at ON accounting.accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_deleted_at ON accounting.accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_parent_account_id ON accounting.accounts (parent_account_id);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_status ON accounting.accounts (status);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_tenant ON accounting.accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_tenant_id ON accounting.accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_accounts_updated_at ON accounting.accounts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_accounts_tenant_id ON accounting.accounts (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.books (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(40) NOT NULL,
  currency varchar(3) NOT NULL,
  legal_entity_id text NOT NULL,
  name varchar(160) NOT NULL,
  standard varchar(24) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (standard IN ('ifrs', 'ind_as', 'local', 'management')),
  CHECK (status IN ('draft', 'active', 'closed', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_books_code ON accounting.books (code);
CREATE INDEX IF NOT EXISTS idx_accounting_books_created_at ON accounting.books (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_books_currency ON accounting.books (currency);
CREATE INDEX IF NOT EXISTS idx_accounting_books_deleted_at ON accounting.books (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_books_legal_entity_id ON accounting.books (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_accounting_books_standard ON accounting.books (standard);
CREATE INDEX IF NOT EXISTS idx_accounting_books_status ON accounting.books (status);
CREATE INDEX IF NOT EXISTS idx_accounting_books_tenant ON accounting.books (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_books_tenant_id ON accounting.books (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_books_updated_at ON accounting.books (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_books_tenant_id ON accounting.books (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.close_tasks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(60) NOT NULL,
  completed_at timestamptz,
  evidence jsonb,
  fiscal_period_id text NOT NULL,
  name varchar(160) NOT NULL,
  sequence integer NOT NULL DEFAULT 1,
  status varchar(20) NOT NULL DEFAULT 'pending',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('pending', 'in_progress', 'blocked', 'completed', 'waived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_code ON accounting.close_tasks (code);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_completed_at ON accounting.close_tasks (completed_at);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_created_at ON accounting.close_tasks (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_deleted_at ON accounting.close_tasks (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_fiscal_period_id ON accounting.close_tasks (fiscal_period_id);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_status ON accounting.close_tasks (status);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_tenant ON accounting.close_tasks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_tenant_id ON accounting.close_tasks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_close_tasks_updated_at ON accounting.close_tasks (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_close_tasks_tenant_id ON accounting.close_tasks (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.periods (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accounting_book_id text NOT NULL,
  closed_at timestamptz,
  code varchar(40) NOT NULL,
  ends_on timestamptz NOT NULL,
  name varchar(120) NOT NULL,
  starts_on timestamptz NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'open',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('future', 'open', 'soft_closed', 'hard_closed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_accounting_book_id ON accounting.periods (accounting_book_id);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_closed_at ON accounting.periods (closed_at);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_code ON accounting.periods (code);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_created_at ON accounting.periods (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_deleted_at ON accounting.periods (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_ends_on ON accounting.periods (ends_on);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_starts_on ON accounting.periods (starts_on);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_status ON accounting.periods (status);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_tenant ON accounting.periods (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_tenant_id ON accounting.periods (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_periods_updated_at ON accounting.periods (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_periods_tenant_id ON accounting.periods (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.journal_headers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accounting_book_id text NOT NULL,
  currency varchar(3) NOT NULL,
  description text,
  fiscal_period_id text NOT NULL,
  metadata_json jsonb,
  number varchar(60) NOT NULL,
  posted_at timestamptz,
  posting_date timestamptz NOT NULL,
  reversal_of_id text,
  source_module varchar(60) NOT NULL,
  source_ref varchar(100) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'draft',
  total_credit numeric(24,8) NOT NULL DEFAULT 0,
  total_debit numeric(24,8) NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  revision integer NOT NULL DEFAULT 1,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'submitted', 'approved', 'posted', 'reversed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_accounting_book_id ON accounting.journal_headers (accounting_book_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_created_at ON accounting.journal_headers (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_currency ON accounting.journal_headers (currency);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_deleted_at ON accounting.journal_headers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_fiscal_period_id ON accounting.journal_headers (fiscal_period_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_number ON accounting.journal_headers (number);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_posted_at ON accounting.journal_headers (posted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_posting_date ON accounting.journal_headers (posting_date);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_reversal_of_id ON accounting.journal_headers (reversal_of_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_source_module ON accounting.journal_headers (source_module);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_source_ref ON accounting.journal_headers (source_ref);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_status ON accounting.journal_headers (status);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_tenant ON accounting.journal_headers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_tenant_id ON accounting.journal_headers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_headers_updated_at ON accounting.journal_headers (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_journal_headers_tenant_id ON accounting.journal_headers (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.journal_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id text NOT NULL,
  base_credit numeric(24,8) NOT NULL DEFAULT 0,
  base_debit numeric(24,8) NOT NULL DEFAULT 0,
  credit numeric(24,8) NOT NULL DEFAULT 0,
  currency varchar(3) NOT NULL,
  debit numeric(24,8) NOT NULL DEFAULT 0,
  description text,
  dimensions jsonb,
  exchange_rate numeric(24,12) NOT NULL DEFAULT 1,
  journal_entry_id text NOT NULL,
  line_number integer NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_lines_account_id ON accounting.journal_lines (account_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_lines_created_at ON accounting.journal_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_lines_currency ON accounting.journal_lines (currency);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_lines_deleted_at ON accounting.journal_lines (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_lines_journal_entry_id ON accounting.journal_lines (journal_entry_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_lines_tenant ON accounting.journal_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_lines_tenant_id ON accounting.journal_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_lines_updated_at ON accounting.journal_lines (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_journal_lines_tenant_id ON accounting.journal_lines (id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.ledger_balances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id text NOT NULL,
  accounting_book_id text NOT NULL,
  credit numeric(24,8) NOT NULL DEFAULT 0,
  currency varchar(3) NOT NULL,
  debit numeric(24,8) NOT NULL DEFAULT 0,
  fiscal_period_id text NOT NULL,
  net numeric(24,8) NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_account_id ON accounting.ledger_balances (account_id);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_accounting_book_id ON accounting.ledger_balances (accounting_book_id);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_created_at ON accounting.ledger_balances (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_currency ON accounting.ledger_balances (currency);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_deleted_at ON accounting.ledger_balances (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_fiscal_period_id ON accounting.ledger_balances (fiscal_period_id);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_tenant ON accounting.ledger_balances (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_tenant_id ON accounting.ledger_balances (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_ledger_balances_updated_at ON accounting.ledger_balances (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_ledger_balances_tenant_id ON accounting.ledger_balances (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_accounting_ledger_balance_bucket ON accounting.ledger_balances (tenant_id, accounting_book_id, fiscal_period_id, account_id, currency) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS accounting.journal_line_sources (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  journal_line_id uuid NOT NULL,
  source_module varchar(64) NOT NULL,
  source_type varchar(64) NOT NULL,
  source_ref varchar(255) NOT NULL,
  source_event_id uuid NOT NULL CHECK (substring(source_event_id::text from 15 for 1) = '7'),
  source_event_version integer NOT NULL CHECK (source_event_version > 0),
  source_digest char(64) NOT NULL CHECK (source_digest ~ '^[0-9a-f]{64}$'),
  allocated_amount numeric(24,8) NOT NULL CHECK (allocated_amount >= 0),
  CONSTRAINT uq_accounting_journal_line_sources_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_journal_line_sources_journal_line_id_source_event_id_source_module_tenant_id UNIQUE (tenant_id, source_module, source_event_id, journal_line_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_line_sources_tenant ON accounting.journal_line_sources (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_line_sources_line ON accounting.journal_line_sources (tenant_id, journal_line_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_line_sources_source ON accounting.journal_line_sources (tenant_id, source_module, source_type, source_ref);
CREATE INDEX IF NOT EXISTS idx_acct_journal_line_sources_created_at ON accounting.journal_line_sources (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_journal_line_sources_fk_journal_line_id_tenant_id ON accounting.journal_line_sources (journal_line_id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.journal_reversals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  original_journal_id uuid NOT NULL,
  reversal_journal_id uuid NOT NULL,
  reason varchar(500) NOT NULL,
  workflow_decision_ref varchar(255),
  reversed_by varchar(255) NOT NULL,
  reversed_at timestamptz NOT NULL,
  CONSTRAINT uq_accounting_journal_reversals_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_journal_reversals_original_journal_id_tenant_id UNIQUE (tenant_id, original_journal_id),
  CONSTRAINT uq_accounting_journal_reversals_reversal_journal_id_tenant_id UNIQUE (tenant_id, reversal_journal_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_reversals_tenant ON accounting.journal_reversals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_reversals_original ON accounting.journal_reversals (tenant_id, original_journal_id);
CREATE INDEX IF NOT EXISTS idx_accounting_journal_reversals_reversal ON accounting.journal_reversals (tenant_id, reversal_journal_id);
CREATE INDEX IF NOT EXISTS idx_acct_journal_reversals_created_at ON accounting.journal_reversals (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_journal_reversals_fk_original_journal_id_tenant_id ON accounting.journal_reversals (original_journal_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_journal_reversals_fk_reversal_journal_id_tenant_id ON accounting.journal_reversals (reversal_journal_id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.source_streams (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  source_module varchar(64) NOT NULL,
  stream_code varchar(64) NOT NULL,
  event_type varchar(128) NOT NULL,
  event_version integer NOT NULL CHECK (event_version > 0),
  control_account_id uuid NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('draft','active','suspended','retired')),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  CONSTRAINT uq_accounting_source_streams_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_source_streams_source_module_stream_code_tenant_id_version UNIQUE (tenant_id, source_module, stream_code, version),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_source_streams_tenant ON accounting.source_streams (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_source_streams_control ON accounting.source_streams (tenant_id, control_account_id);
CREATE INDEX IF NOT EXISTS idx_accounting_source_streams_active ON accounting.source_streams (tenant_id, source_module, status, effective_from);
CREATE INDEX IF NOT EXISTS idx_acct_source_streams_created_at ON accounting.source_streams (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_source_streams_fk_control_account_id_tenant_id ON accounting.source_streams (control_account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_source_streams_updated_at ON accounting.source_streams (updated_at);

CREATE TABLE IF NOT EXISTS accounting.subledger_batches (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  source_stream_id uuid NOT NULL,
  source_batch_ref varchar(255) NOT NULL,
  source_watermark varchar(255) NOT NULL,
  source_count bigint NOT NULL CHECK (source_count >= 0),
  source_debit numeric(24,8) NOT NULL CHECK (source_debit >= 0),
  source_credit numeric(24,8) NOT NULL CHECK (source_credit >= 0),
  payload_digest char(64) NOT NULL CHECK (payload_digest ~ '^[0-9a-f]{64}$'),
  status varchar(24) NOT NULL CHECK (status IN ('received','validated','posted','rejected','reconciliation_required')),
  journal_id uuid,
  failure_code varchar(64),
  received_at timestamptz NOT NULL,
  completed_at timestamptz,
  CONSTRAINT uq_accounting_subledger_batches_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_subledger_batches_source_batch_ref_source_stream_id_tenant_id UNIQUE (tenant_id, source_stream_id, source_batch_ref),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_batches_tenant ON accounting.subledger_batches (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_batches_stream ON accounting.subledger_batches (tenant_id, source_stream_id, status);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_batches_journal ON accounting.subledger_batches (tenant_id, journal_id);
CREATE INDEX IF NOT EXISTS idx_acct_subledger_batches_created_at ON accounting.subledger_batches (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_subledger_batches_fk_journal_id_tenant_id ON accounting.subledger_batches (journal_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_subledger_batches_fk_source_stream_id_tenant_id ON accounting.subledger_batches (source_stream_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_subledger_batches_updated_at ON accounting.subledger_batches (updated_at);

CREATE TABLE IF NOT EXISTS accounting.subledger_batch_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  batch_id uuid NOT NULL,
  source_event_id uuid NOT NULL CHECK (substring(source_event_id::text from 15 for 1) = '7'),
  source_ref varchar(255) NOT NULL,
  source_digest char(64) NOT NULL CHECK (source_digest ~ '^[0-9a-f]{64}$'),
  debit numeric(24,8) NOT NULL CHECK (debit >= 0),
  credit numeric(24,8) NOT NULL CHECK (credit >= 0),
  currency char(3) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('accepted','rejected','posted')),
  failure_code varchar(64),
  source_line_id uuid CHECK (source_line_id IS NULL OR substring(source_line_id::text from 15 for 1) = '7'),
  CONSTRAINT uq_accounting_subledger_batch_items_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_subledger_batch_items_batch_id_source_event_id_tenant_id UNIQUE (tenant_id, batch_id, source_event_id),
  CHECK ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0)),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_batch_items_tenant ON accounting.subledger_batch_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_batch_items_batch ON accounting.subledger_batch_items (tenant_id, batch_id, status);
CREATE INDEX IF NOT EXISTS idx_acct_subledger_batch_items_created_at ON accounting.subledger_batch_items (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_subledger_batch_items_fk_batch_id_tenant_id ON accounting.subledger_batch_items (batch_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_accounting_subledger_batch_source_line ON accounting.subledger_batch_items (tenant_id, batch_id, source_line_id) WHERE source_line_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS accounting.balance_checkpoints (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  accounting_book_id uuid NOT NULL,
  fiscal_period_id uuid NOT NULL,
  posting_sequence bigint NOT NULL CHECK (posting_sequence >= 0),
  balance_digest char(64) NOT NULL CHECK (balance_digest ~ '^[0-9a-f]{64}$'),
  journal_count bigint NOT NULL CHECK (journal_count >= 0),
  debit_total numeric(24,8) NOT NULL CHECK (debit_total >= 0),
  credit_total numeric(24,8) NOT NULL CHECK (credit_total >= 0),
  status varchar(24) NOT NULL CHECK (status IN ('verified','mismatch')),
  verified_at timestamptz NOT NULL,
  CONSTRAINT uq_accounting_balance_checkpoints_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_balance_checkpoints_accounting_book_id_fiscal_period_id_posting_sequence_tenant_id UNIQUE (tenant_id, accounting_book_id, fiscal_period_id, posting_sequence),
  CHECK (debit_total = credit_total),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_balance_checkpoints_tenant ON accounting.balance_checkpoints (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_balance_checkpoints_book_period ON accounting.balance_checkpoints (tenant_id, accounting_book_id, fiscal_period_id);
CREATE INDEX IF NOT EXISTS idx_acct_balance_checkpoints_created_at ON accounting.balance_checkpoints (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_balance_checkpoints_fk_accounting_book_id_tenant_id ON accounting.balance_checkpoints (accounting_book_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_balance_checkpoints_fk_fiscal_period_id_tenant_id ON accounting.balance_checkpoints (fiscal_period_id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.recurring_journals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  accounting_book_id uuid NOT NULL,
  code varchar(64) NOT NULL,
  description text NOT NULL,
  schedule_ref varchar(255) NOT NULL,
  next_run_at timestamptz,
  status varchar(24) NOT NULL CHECK (status IN ('draft','active','paused','retired')),
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  CONSTRAINT uq_accounting_recurring_journals_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_recurring_journals_accounting_book_id_code_tenant_id_version UNIQUE (tenant_id, accounting_book_id, code, version),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_recurring_journals_tenant ON accounting.recurring_journals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_recurring_journals_due ON accounting.recurring_journals (tenant_id, status, next_run_at);
CREATE INDEX IF NOT EXISTS idx_acct_recurring_journals_created_at ON accounting.recurring_journals (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_recurring_journals_fk_accounting_book_id_tenant_id ON accounting.recurring_journals (accounting_book_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_recurring_journals_updated_at ON accounting.recurring_journals (updated_at);

CREATE TABLE IF NOT EXISTS accounting.recurring_journal_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  recurring_journal_id uuid NOT NULL,
  line_number integer NOT NULL CHECK (line_number > 0),
  account_id uuid NOT NULL,
  debit numeric(24,8) NOT NULL DEFAULT 0 CHECK (debit >= 0),
  credit numeric(24,8) NOT NULL DEFAULT 0 CHECK (credit >= 0),
  currency char(3) NOT NULL,
  dimension_values jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(dimension_values) = 'object'),
  CONSTRAINT uq_accounting_recurring_journal_lines_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_recurring_journal_lines_line_number_recurring_journal_id_tenant_id UNIQUE (tenant_id, recurring_journal_id, line_number),
  CHECK ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0)),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_recurring_journal_lines_tenant ON accounting.recurring_journal_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_recurring_journal_lines_parent ON accounting.recurring_journal_lines (tenant_id, recurring_journal_id);
CREATE INDEX IF NOT EXISTS idx_accounting_recurring_journal_lines_account ON accounting.recurring_journal_lines (tenant_id, account_id);
CREATE INDEX IF NOT EXISTS idx_acct_recurring_journal_lines_created_at ON accounting.recurring_journal_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_recurring_journal_lines_fk_account_id_tenant_id ON accounting.recurring_journal_lines (account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_recurring_journal_lines_fk_recurring_journal_id_tenant_id ON accounting.recurring_journal_lines (recurring_journal_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_recurring_journal_lines_updated_at ON accounting.recurring_journal_lines (updated_at);

CREATE TABLE IF NOT EXISTS accounting.allocation_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  accounting_book_id uuid NOT NULL,
  code varchar(64) NOT NULL,
  basis varchar(32) NOT NULL CHECK (basis IN ('fixed_percentage','source_balance','external_driver')),
  source_account_id uuid NOT NULL,
  external_driver_ref varchar(255),
  status varchar(24) NOT NULL CHECK (status IN ('draft','active','retired')),
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  effective_from date NOT NULL,
  effective_to date,
  CONSTRAINT uq_accounting_allocation_rules_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_allocation_rules_accounting_book_id_code_tenant_id_version UNIQUE (tenant_id, accounting_book_id, code, version),
  CHECK (effective_to IS NULL OR effective_to >= effective_from),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_rules_tenant ON accounting.allocation_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_rules_book ON accounting.allocation_rules (tenant_id, accounting_book_id, status);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_rules_source ON accounting.allocation_rules (tenant_id, source_account_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_rules_created_at ON accounting.allocation_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_rules_fk_accounting_book_id_tenant_id ON accounting.allocation_rules (accounting_book_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_rules_fk_source_account_id_tenant_id ON accounting.allocation_rules (source_account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_rules_updated_at ON accounting.allocation_rules (updated_at);

CREATE TABLE IF NOT EXISTS accounting.allocation_rule_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  allocation_rule_id uuid NOT NULL,
  line_number integer NOT NULL CHECK (line_number > 0),
  target_account_id uuid NOT NULL,
  percentage numeric(9,6),
  dimension_values jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(dimension_values) = 'object'),
  CONSTRAINT uq_accounting_allocation_rule_lines_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_allocation_rule_lines_allocation_rule_id_line_number_tenant_id UNIQUE (tenant_id, allocation_rule_id, line_number),
  CHECK (percentage IS NULL OR (percentage > 0 AND percentage <= 100)),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_rule_lines_tenant ON accounting.allocation_rule_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_rule_lines_rule ON accounting.allocation_rule_lines (tenant_id, allocation_rule_id);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_rule_lines_account ON accounting.allocation_rule_lines (tenant_id, target_account_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_rule_lines_created_at ON accounting.allocation_rule_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_rule_lines_fk_allocation_rule_id_tenant_id ON accounting.allocation_rule_lines (allocation_rule_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_rule_lines_fk_target_account_id_tenant_id ON accounting.allocation_rule_lines (target_account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_rule_lines_updated_at ON accounting.allocation_rule_lines (updated_at);

CREATE TABLE IF NOT EXISTS accounting.allocation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  allocation_rule_id uuid NOT NULL,
  fiscal_period_id uuid NOT NULL,
  input_digest char(64) NOT NULL CHECK (input_digest ~ '^[0-9a-f]{64}$'),
  journal_id uuid,
  status varchar(24) NOT NULL CHECK (status IN ('pending','approved','posted','failed','reversed')),
  workflow_decision_ref varchar(255),
  failure_code varchar(64),
  completed_at timestamptz,
  CONSTRAINT uq_accounting_allocation_runs_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_allocation_runs_allocation_rule_id_fiscal_period_id_input_digest_tenant_id UNIQUE (tenant_id, allocation_rule_id, fiscal_period_id, input_digest),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_runs_tenant ON accounting.allocation_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_runs_rule ON accounting.allocation_runs (tenant_id, allocation_rule_id, fiscal_period_id);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_runs_period ON accounting.allocation_runs (tenant_id, fiscal_period_id, status);
CREATE INDEX IF NOT EXISTS idx_accounting_allocation_runs_journal ON accounting.allocation_runs (tenant_id, journal_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_runs_created_at ON accounting.allocation_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_runs_fk_allocation_rule_id_tenant_id ON accounting.allocation_runs (allocation_rule_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_runs_fk_fiscal_period_id_tenant_id ON accounting.allocation_runs (fiscal_period_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_allocation_runs_fk_journal_id_tenant_id ON accounting.allocation_runs (journal_id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.close_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  accounting_book_id uuid NOT NULL,
  fiscal_period_id uuid NOT NULL,
  workflow_request_ref varchar(255) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('open','blocked','approved','completed','reopened','failed')),
  control_digest char(64),
  started_by varchar(255) NOT NULL,
  started_at timestamptz NOT NULL,
  completed_at timestamptz,
  CONSTRAINT uq_accounting_close_runs_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_close_runs_accounting_book_id_fiscal_period_id_started_at_tenant_id UNIQUE (tenant_id, accounting_book_id, fiscal_period_id, started_at),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_close_runs_tenant ON accounting.close_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_close_runs_period ON accounting.close_runs (tenant_id, accounting_book_id, fiscal_period_id, status);
CREATE INDEX IF NOT EXISTS idx_acct_close_runs_created_at ON accounting.close_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_close_runs_fk_accounting_book_id_tenant_id ON accounting.close_runs (accounting_book_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_close_runs_fk_fiscal_period_id_tenant_id ON accounting.close_runs (fiscal_period_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_close_runs_updated_at ON accounting.close_runs (updated_at);

CREATE TABLE IF NOT EXISTS accounting.reconciliation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  accounting_book_id uuid NOT NULL,
  fiscal_period_id uuid NOT NULL,
  reconciliation_type varchar(32) NOT NULL CHECK (reconciliation_type IN ('source','bank','clearing','control_account','balance_rebuild')),
  source_module varchar(64) NOT NULL,
  source_snapshot_ref varchar(255) NOT NULL,
  source_digest char(64) NOT NULL CHECK (source_digest ~ '^[0-9a-f]{64}$'),
  ledger_digest char(64) NOT NULL CHECK (ledger_digest ~ '^[0-9a-f]{64}$'),
  status varchar(24) NOT NULL CHECK (status IN ('running','matched','differences_found','certified','failed')),
  difference_count bigint NOT NULL DEFAULT 0 CHECK (difference_count >= 0),
  started_at timestamptz NOT NULL,
  completed_at timestamptz,
  CONSTRAINT uq_accounting_reconciliation_runs_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_reconciliation_runs_tenant ON accounting.reconciliation_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_reconciliation_runs_period ON accounting.reconciliation_runs (tenant_id, accounting_book_id, fiscal_period_id, reconciliation_type, status);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_runs_created_at ON accounting.reconciliation_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_runs_fk_accounting_book_id_tenant_id ON accounting.reconciliation_runs (accounting_book_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_runs_fk_fiscal_period_id_tenant_id ON accounting.reconciliation_runs (fiscal_period_id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.reconciliation_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  reconciliation_run_id uuid NOT NULL,
  source_ref varchar(255) NOT NULL,
  journal_id uuid,
  account_id uuid,
  source_amount numeric(24,8) NOT NULL,
  ledger_amount numeric(24,8) NOT NULL,
  difference_amount numeric(24,8) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('matched','unmatched','explained','adjusted')),
  explanation text,
  adjustment_journal_id uuid,
  resolved_by varchar(255),
  resolved_at timestamptz,
  CONSTRAINT uq_accounting_reconciliation_items_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_reconciliation_items_reconciliation_run_id_source_ref_tenant_id UNIQUE (tenant_id, reconciliation_run_id, source_ref),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_reconciliation_items_tenant ON accounting.reconciliation_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_reconciliation_items_run ON accounting.reconciliation_items (tenant_id, reconciliation_run_id, status);
CREATE INDEX IF NOT EXISTS idx_accounting_reconciliation_items_journal ON accounting.reconciliation_items (tenant_id, journal_id);
CREATE INDEX IF NOT EXISTS idx_accounting_reconciliation_items_account ON accounting.reconciliation_items (tenant_id, account_id);
CREATE INDEX IF NOT EXISTS idx_accounting_reconciliation_items_adjustment ON accounting.reconciliation_items (tenant_id, adjustment_journal_id);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_items_created_at ON accounting.reconciliation_items (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_items_fk_account_id_tenant_id ON accounting.reconciliation_items (account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_items_fk_adjustment_journal_id_tenant_id ON accounting.reconciliation_items (adjustment_journal_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_items_fk_journal_id_tenant_id ON accounting.reconciliation_items (journal_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_items_fk_reconciliation_run_id_tenant_id ON accounting.reconciliation_items (reconciliation_run_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_reconciliation_items_updated_at ON accounting.reconciliation_items (updated_at);

CREATE TABLE IF NOT EXISTS accounting.integrity_findings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  accounting_book_id uuid NOT NULL,
  fiscal_period_id uuid,
  finding_type varchar(64) NOT NULL,
  severity varchar(16) NOT NULL CHECK (severity IN ('info','warning','error','critical')),
  resource_type varchar(64) NOT NULL,
  resource_ref varchar(255) NOT NULL,
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  status varchar(24) NOT NULL CHECK (status IN ('open','investigating','resolved','accepted_risk')),
  resolution text,
  resolved_by varchar(255),
  resolved_at timestamptz,
  CONSTRAINT uq_accounting_integrity_findings_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_integrity_findings_tenant ON accounting.integrity_findings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_integrity_findings_open ON accounting.integrity_findings (tenant_id, severity, status, created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_integrity_findings_book ON accounting.integrity_findings (tenant_id, accounting_book_id, fiscal_period_id);
CREATE INDEX IF NOT EXISTS idx_acct_integrity_findings_created_at ON accounting.integrity_findings (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_integrity_findings_fk_accounting_book_id_tenant_id ON accounting.integrity_findings (accounting_book_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_integrity_findings_fk_fiscal_period_id_tenant_id ON accounting.integrity_findings (fiscal_period_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_integrity_findings_updated_at ON accounting.integrity_findings (updated_at);

CREATE TABLE IF NOT EXISTS accounting.statement_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  accounting_book_id uuid NOT NULL,
  code varchar(64) NOT NULL,
  statement_type varchar(24) NOT NULL CHECK (statement_type IN ('trial_balance','profit_loss','balance_sheet','cash_flow')),
  name varchar(160) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('draft','published','retired')),
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  effective_from date NOT NULL,
  effective_to date,
  CONSTRAINT uq_accounting_statement_definitions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_statement_definitions_accounting_book_id_code_tenant_id_version UNIQUE (tenant_id, accounting_book_id, code, version),
  CHECK (effective_to IS NULL OR effective_to >= effective_from),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_definitions_tenant ON accounting.statement_definitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_definitions_book ON accounting.statement_definitions (tenant_id, accounting_book_id, statement_type, status);
CREATE INDEX IF NOT EXISTS idx_acct_statement_definitions_created_at ON accounting.statement_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_statement_definitions_fk_accounting_book_id_tenant_id ON accounting.statement_definitions (accounting_book_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_statement_definitions_updated_at ON accounting.statement_definitions (updated_at);

CREATE TABLE IF NOT EXISTS accounting.statement_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  statement_definition_id uuid NOT NULL,
  parent_line_id uuid,
  line_code varchar(64) NOT NULL,
  label varchar(160) NOT NULL,
  sequence integer NOT NULL CHECK (sequence > 0),
  line_type varchar(24) NOT NULL CHECK (line_type IN ('heading','account_total','formula','subtotal','total')),
  account_type varchar(24),
  account_ref uuid,
  formula_json jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(formula_json) = 'object'),
  cash_flow_class varchar(24),
  CONSTRAINT uq_accounting_statement_lines_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_statement_lines_line_code_statement_definition_id_tenant_id UNIQUE (tenant_id, statement_definition_id, line_code),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_lines_tenant ON accounting.statement_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_lines_definition ON accounting.statement_lines (tenant_id, statement_definition_id, sequence);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_lines_parent ON accounting.statement_lines (tenant_id, parent_line_id);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_lines_account ON accounting.statement_lines (tenant_id, account_ref);
CREATE INDEX IF NOT EXISTS idx_acct_statement_lines_created_at ON accounting.statement_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_statement_lines_fk_account_ref_tenant_id ON accounting.statement_lines (account_ref, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_statement_lines_fk_parent_line_id_tenant_id ON accounting.statement_lines (parent_line_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_statement_lines_fk_statement_definition_id_tenant_id ON accounting.statement_lines (statement_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_statement_lines_updated_at ON accounting.statement_lines (updated_at);

CREATE TABLE IF NOT EXISTS accounting.statement_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  statement_definition_id uuid NOT NULL,
  fiscal_period_id uuid NOT NULL,
  as_of_date date NOT NULL,
  ledger_checkpoint_ref uuid NOT NULL,
  parameters_json jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(parameters_json) = 'object'),
  result_json jsonb NOT NULL CHECK (jsonb_typeof(result_json) = 'object'),
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  status varchar(24) NOT NULL CHECK (status IN ('generated','certified','superseded')),
  generated_by varchar(255) NOT NULL,
  generated_at timestamptz NOT NULL,
  certified_by varchar(255),
  certified_at timestamptz,
  CONSTRAINT uq_accounting_statement_runs_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_runs_tenant ON accounting.statement_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_runs_definition ON accounting.statement_runs (tenant_id, statement_definition_id, fiscal_period_id, status);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_runs_period ON accounting.statement_runs (tenant_id, fiscal_period_id, as_of_date);
CREATE INDEX IF NOT EXISTS idx_accounting_statement_runs_checkpoint ON accounting.statement_runs (tenant_id, ledger_checkpoint_ref);
CREATE INDEX IF NOT EXISTS idx_acct_statement_runs_created_at ON accounting.statement_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_acct_statement_runs_fk_fiscal_period_id_tenant_id ON accounting.statement_runs (fiscal_period_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_statement_runs_fk_ledger_checkpoint_ref_tenant_id ON accounting.statement_runs (ledger_checkpoint_ref, tenant_id);
CREATE INDEX IF NOT EXISTS idx_acct_statement_runs_fk_statement_definition_id_tenant_id ON accounting.statement_runs (statement_definition_id, tenant_id);

CREATE TABLE IF NOT EXISTS accounting.subledger_account_mappings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  source_stream_id uuid NOT NULL,
  account_ref varchar(128) NOT NULL,
  account_id uuid NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  status varchar(24) NOT NULL CHECK (status IN ('draft','active','retired')),
  version bigint NOT NULL CHECK (version > 0),
  CONSTRAINT uq_accounting_subledger_account_mappings_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_subledger_account_mappings_account_ref_source_stream_id_tenant_id_version UNIQUE (tenant_id, source_stream_id, account_ref, version),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_mappings_effective ON accounting.subledger_account_mappings (tenant_id, source_stream_id, account_ref, status, effective_from);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_mappings_stream ON accounting.subledger_account_mappings (source_stream_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_mappings_account ON accounting.subledger_account_mappings (account_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_mappings_created ON accounting.subledger_account_mappings (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_mappings_updated ON accounting.subledger_account_mappings (updated_at);

CREATE TABLE IF NOT EXISTS accounting.subledger_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  fact_id uuid NOT NULL CHECK (substring(fact_id::text from 15 for 1) = '7'),
  source_event_id uuid NOT NULL CHECK (substring(source_event_id::text from 15 for 1) = '7'),
  source_module varchar(64) NOT NULL,
  source_event_type varchar(128) NOT NULL,
  source_event_version integer NOT NULL CHECK (source_event_version > 0),
  source_resource_type varchar(64) NOT NULL,
  source_resource_id varchar(255) NOT NULL,
  source_resource_version bigint NOT NULL CHECK (source_resource_version > 0),
  fact_digest char(64) NOT NULL CHECK (fact_digest ~ '^[0-9a-f]{64}$'),
  source_stream_id uuid,
  journal_id uuid,
  status varchar(24) NOT NULL CHECK (status IN ('accepted','rejected')),
  reason_code varchar(64),
  decided_at timestamptz NOT NULL,
  recovery_status text NOT NULL DEFAULT 'none' CHECK (recovery_status IN('none','repost_requested','compensation_required','rejected')),
  recovery_version bigint NOT NULL DEFAULT 1 CHECK (recovery_version>0),
  recovery_command_id uuid,
  recovery_reason text,
  recovery_source_evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(recovery_source_evidence_refs)='array'),
  recovery_request_digest char(64),
  recovery_result_digest char(64),
  recovery_event_id uuid,
  recovery_audit_event_id uuid,
  CONSTRAINT uq_accounting_subledger_decisions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_accounting_subledger_decisions_fact_id_tenant_id UNIQUE (tenant_id, fact_id),
  CONSTRAINT uq_accounting_subledger_decisions_source_event_id_tenant_id UNIQUE (tenant_id, source_event_id),
  CHECK ((status = 'accepted' AND journal_id IS NOT NULL AND reason_code IS NULL) OR (status = 'rejected' AND journal_id IS NULL AND reason_code IS NOT NULL)),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_decisions_source ON accounting.subledger_decisions (tenant_id, source_module, source_resource_type, source_resource_id, source_resource_version);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_decisions_status ON accounting.subledger_decisions (tenant_id, status, decided_at);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_decisions_stream ON accounting.subledger_decisions (source_stream_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_decisions_journal ON accounting.subledger_decisions (journal_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_decisions_created ON accounting.subledger_decisions (created_at);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_decisions_fact ON accounting.subledger_decisions (fact_id);
CREATE INDEX IF NOT EXISTS idx_accounting_subledger_decisions_event ON accounting.subledger_decisions (source_event_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_accounting_source_recovery_command ON accounting.subledger_decisions (tenant_id, recovery_command_id) WHERE recovery_command_id IS NOT NULL;
