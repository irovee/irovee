-- Pilot OSS DDL for finance: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS finance;

CREATE TABLE IF NOT EXISTS finance.bank_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_mask varchar(40) NOT NULL,
  bank_name varchar(160) NOT NULL,
  code varchar(60) NOT NULL,
  currency varchar(3) NOT NULL,
  legal_entity_id text NOT NULL,
  name varchar(160) NOT NULL,
  secret_ref varchar(255),
  status varchar(24) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('pending', 'active', 'suspended', 'closed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_code ON finance.bank_accounts (code);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_created_at ON finance.bank_accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_currency ON finance.bank_accounts (currency);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_deleted_at ON finance.bank_accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_legal_entity_id ON finance.bank_accounts (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_status ON finance.bank_accounts (status);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_tenant ON finance.bank_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_tenant_id ON finance.bank_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_bank_accounts_updated_at ON finance.bank_accounts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_bank_accounts_tenant_id ON finance.bank_accounts (id, tenant_id);

CREATE TABLE IF NOT EXISTS finance.budgets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(60) NOT NULL,
  currency varchar(3) NOT NULL,
  ends_on timestamptz NOT NULL,
  finance_book_id text NOT NULL,
  name varchar(160) NOT NULL,
  scenario varchar(24) NOT NULL,
  starts_on timestamptz NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  legal_entity_id text NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (scenario IN ('budget', 'forecast', 'best_case', 'worst_case')),
  CHECK (status IN ('draft', 'submitted', 'approved', 'locked', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_code ON finance.budgets (code);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_created_at ON finance.budgets (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_deleted_at ON finance.budgets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_ends_on ON finance.budgets (ends_on);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_finance_book_id ON finance.budgets (finance_book_id);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_scenario ON finance.budgets (scenario);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_starts_on ON finance.budgets (starts_on);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_status ON finance.budgets (status);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_tenant ON finance.budgets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_tenant_id ON finance.budgets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_updated_at ON finance.budgets (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_budgets_tenant_id ON finance.budgets (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_budgets_legal_entity_id ON finance.budgets (legal_entity_id);

CREATE TABLE IF NOT EXISTS finance.command_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_key varchar(100) NOT NULL,
  expected_revision integer NOT NULL DEFAULT 0,
  idempotency_key varchar(160) NOT NULL,
  input jsonb NOT NULL,
  result jsonb,
  status varchar(24) NOT NULL DEFAULT 'queued',
  subject_id varchar(80) NOT NULL,
  subject_module varchar(60) NOT NULL,
  subject_resource varchar(80) NOT NULL,
  deleted_at timestamptz,
  worker_id varchar(160),
  lease_expires_at timestamptz,
  attempts integer NOT NULL DEFAULT 0,
  next_attempt_at timestamptz,
  last_error text,
  completed_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  request_digest char(64) NOT NULL,
  CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'cancelled')),
  CHECK (request_digest ~ '^[0-9a-f]{64}$'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_command_key ON finance.command_runs (command_key);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_created_at ON finance.command_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_deleted_at ON finance.command_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_idempotency_key ON finance.command_runs (idempotency_key);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_status ON finance.command_runs (status);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_subject_id ON finance.command_runs (subject_id);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_subject_module ON finance.command_runs (subject_module);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_subject_resource ON finance.command_runs (subject_resource);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_tenant ON finance.command_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_tenant_id ON finance.command_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_updated_at ON finance.command_runs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_command_runs_tenant_id ON finance.command_runs (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_command_runs_tenant_idempotency ON finance.command_runs (tenant_id, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_worker_claim ON finance.command_runs (status, next_attempt_at, lease_expires_at, created_at, id);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_lease_expires_at ON finance.command_runs (lease_expires_at);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_next_attempt_at ON finance.command_runs (next_attempt_at);
CREATE INDEX IF NOT EXISTS idx_finance_command_runs_completed_at ON finance.command_runs (completed_at);

CREATE TABLE IF NOT EXISTS finance.exchange_rates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  base_currency varchar(3) NOT NULL,
  effective_at timestamptz NOT NULL,
  quote_currency varchar(3) NOT NULL,
  rate numeric(24,12) NOT NULL,
  rate_type varchar(24) NOT NULL,
  source varchar(80) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (rate_type IN ('spot', 'average', 'closing', 'budget')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_base_currency ON finance.exchange_rates (base_currency);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_created_at ON finance.exchange_rates (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_deleted_at ON finance.exchange_rates (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_effective_at ON finance.exchange_rates (effective_at);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_quote_currency ON finance.exchange_rates (quote_currency);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_rate_type ON finance.exchange_rates (rate_type);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_tenant ON finance.exchange_rates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_tenant_id ON finance.exchange_rates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_exchange_rates_updated_at ON finance.exchange_rates (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_exchange_rates_tenant_id ON finance.exchange_rates (id, tenant_id);

CREATE TABLE IF NOT EXISTS finance.books (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(40) NOT NULL,
  currency varchar(3) NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  legal_entity_id text NOT NULL,
  name varchar(200) NOT NULL,
  standard varchar(24) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (standard IN ('ifrs', 'ind_as', 'local', 'management')),
  CHECK (status IN ('draft', 'active', 'closed', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_books_code ON finance.books (code);
CREATE INDEX IF NOT EXISTS idx_finance_books_created_at ON finance.books (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_books_currency ON finance.books (currency);
CREATE INDEX IF NOT EXISTS idx_finance_books_deleted_at ON finance.books (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_books_legal_entity_id ON finance.books (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_finance_books_standard ON finance.books (standard);
CREATE INDEX IF NOT EXISTS idx_finance_books_status ON finance.books (status);
CREATE INDEX IF NOT EXISTS idx_finance_books_tenant ON finance.books (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_books_tenant_id ON finance.books (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_books_updated_at ON finance.books (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_books_tenant_id ON finance.books (id, tenant_id);

CREATE TABLE IF NOT EXISTS finance.financial_dimensions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  code varchar(60) NOT NULL,
  dimension_type varchar(32) NOT NULL,
  name varchar(160) NOT NULL,
  required_on_posting boolean NOT NULL DEFAULT false,
  value_schema jsonb NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (dimension_type IN ('cost_center', 'department', 'project', 'product', 'region', 'channel', 'custom')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_financial_dimensions_code ON finance.financial_dimensions (code);
CREATE INDEX IF NOT EXISTS idx_finance_financial_dimensions_created_at ON finance.financial_dimensions (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_financial_dimensions_deleted_at ON finance.financial_dimensions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_financial_dimensions_dimension_type ON finance.financial_dimensions (dimension_type);
CREATE INDEX IF NOT EXISTS idx_finance_financial_dimensions_tenant ON finance.financial_dimensions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_financial_dimensions_tenant_id ON finance.financial_dimensions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_financial_dimensions_updated_at ON finance.financial_dimensions (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_financial_dimensions_tenant_id ON finance.financial_dimensions (id, tenant_id);

CREATE TABLE IF NOT EXISTS finance.import_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  format varchar(16) NOT NULL,
  import_type varchar(32) NOT NULL,
  options jsonb,
  result jsonb,
  source_ref varchar(255) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (format IN ('csv', 'json', 'camt053', 'mt940')),
  CHECK (import_type IN ('legacy', 'bank_statement', 'exchange_rate', 'budget', 'journal')),
  CHECK (status IN ('pending', 'validating', 'ready', 'importing', 'completed', 'failed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_import_jobs_created_at ON finance.import_jobs (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_import_jobs_deleted_at ON finance.import_jobs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_import_jobs_import_type ON finance.import_jobs (import_type);
CREATE INDEX IF NOT EXISTS idx_finance_import_jobs_status ON finance.import_jobs (status);
CREATE INDEX IF NOT EXISTS idx_finance_import_jobs_tenant ON finance.import_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_import_jobs_tenant_id ON finance.import_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_import_jobs_updated_at ON finance.import_jobs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_import_jobs_tenant_id ON finance.import_jobs (id, tenant_id);

CREATE TABLE IF NOT EXISTS finance.legal_entities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  base_currency varchar(3) NOT NULL,
  code varchar(40) NOT NULL,
  country_code varchar(2) NOT NULL,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  tax_identifier varchar(80),
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_base_currency ON finance.legal_entities (base_currency);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_code ON finance.legal_entities (code);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_country_code ON finance.legal_entities (country_code);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_created_at ON finance.legal_entities (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_deleted_at ON finance.legal_entities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_status ON finance.legal_entities (status);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_tenant ON finance.legal_entities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_tenant_id ON finance.legal_entities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entities_updated_at ON finance.legal_entities (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_legal_entities_tenant_id ON finance.legal_entities (id, tenant_id);

CREATE TABLE IF NOT EXISTS finance.report_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  definition jsonb NOT NULL,
  name varchar(180) NOT NULL,
  report_type varchar(40) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  version integer NOT NULL DEFAULT 1,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (report_type IN ('trial_balance', 'general_ledger', 'balance_sheet', 'profit_loss', 'cash_flow', 'ar_aging', 'ap_aging', 'budget_variance', 'tax_summary', 'asset_register', 'consolidated')),
  CHECK (status IN ('draft', 'published', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_report_definitions_code ON finance.report_definitions (code);
CREATE INDEX IF NOT EXISTS idx_finance_report_definitions_created_at ON finance.report_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_report_definitions_deleted_at ON finance.report_definitions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_report_definitions_report_type ON finance.report_definitions (report_type);
CREATE INDEX IF NOT EXISTS idx_finance_report_definitions_status ON finance.report_definitions (status);
CREATE INDEX IF NOT EXISTS idx_finance_report_definitions_tenant ON finance.report_definitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_report_definitions_tenant_id ON finance.report_definitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_report_definitions_updated_at ON finance.report_definitions (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_report_definitions_tenant_id ON finance.report_definitions (id, tenant_id);

CREATE TABLE IF NOT EXISTS finance.event_outbox (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  event_type varchar(120) NOT NULL,
  aggregate_type varchar(80) NOT NULL,
  aggregate_id varchar(80) NOT NULL,
  payload jsonb NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  attempts integer NOT NULL DEFAULT 0,
  next_attempt_at timestamptz,
  worker_id varchar(160),
  lease_expires_at timestamptz,
  last_error text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_event_outbox_dispatch ON finance.event_outbox (status, next_attempt_at, created_at);
CREATE INDEX IF NOT EXISTS idx_finance_event_outbox_tenant ON finance.event_outbox (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_finance_event_outbox_created_at ON finance.event_outbox (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_event_outbox_updated_at ON finance.event_outbox (updated_at);
CREATE INDEX IF NOT EXISTS idx_finance_event_outbox_tenant_id ON finance.event_outbox (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_event_outbox_next_attempt_at ON finance.event_outbox (next_attempt_at);
CREATE INDEX IF NOT EXISTS idx_finance_event_outbox_lease_expires_at ON finance.event_outbox (lease_expires_at);

CREATE TABLE IF NOT EXISTS finance.banks (
  id uuid PRIMARY KEY,
  code varchar(50) NOT NULL,
  country_code varchar(2) NOT NULL,
  is_active boolean NOT NULL DEFAULT true,
  name varchar(200) NOT NULL,
  swift_bic varchar(20),
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  country_id uuid NOT NULL,
  last_verified_at timestamptz,
  source_reference varchar(120),
  source_system varchar(80),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_banks_country_code ON finance.banks (country_code);
CREATE INDEX IF NOT EXISTS idx_finance_banks_created_at ON finance.banks (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_banks_deleted_at ON finance.banks (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_banks_is_active ON finance.banks (is_active);
CREATE INDEX IF NOT EXISTS idx_finance_banks_name ON finance.banks (name);
CREATE INDEX IF NOT EXISTS idx_finance_banks_swift_bic ON finance.banks (swift_bic);
CREATE INDEX IF NOT EXISTS idx_finance_banks_updated_at ON finance.banks (updated_at);
  -- folded unique index uniq_finance_bank_code into constraint uq_finance_banks_code_country_code
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_finance_banks_code_country_code') THEN ALTER TABLE finance.banks ADD CONSTRAINT uq_finance_banks_code_country_code UNIQUE (country_code, code); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_banks_tenant_id ON finance.banks (id);
CREATE INDEX IF NOT EXISTS idx_finance_banks_country_id ON finance.banks (country_id);

CREATE TABLE IF NOT EXISTS finance.bank_branches (
  id uuid PRIMARY KEY,
  address_id varchar(36),
  bank_id text NOT NULL,
  branch_code varchar(80) NOT NULL,
  ifsc_code varchar(20),
  is_active boolean NOT NULL DEFAULT true,
  micr_code varchar(20),
  name varchar(200) NOT NULL,
  routing_code varchar(100),
  swift_bic varchar(20),
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  country_id uuid NOT NULL,
  last_verified_at timestamptz,
  routing_code_type varchar(40),
  source_reference varchar(120),
  source_system varchar(80),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_address_id ON finance.bank_branches (address_id);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_bank_id ON finance.bank_branches (bank_id);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_created_at ON finance.bank_branches (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_deleted_at ON finance.bank_branches (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_ifsc_code ON finance.bank_branches (ifsc_code);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_is_active ON finance.bank_branches (is_active);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_micr_code ON finance.bank_branches (micr_code);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_routing_code ON finance.bank_branches (routing_code);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_swift_bic ON finance.bank_branches (swift_bic);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_updated_at ON finance.bank_branches (updated_at);
  -- folded unique index uniq_finance_bank_branch_code into constraint uq_finance_bank_branches_bank_id_branch_code
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_finance_bank_branches_bank_id_branch_code') THEN ALTER TABLE finance.bank_branches ADD CONSTRAINT uq_finance_bank_branches_bank_id_branch_code UNIQUE (bank_id, branch_code); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_finance_bank_branches_tenant_id ON finance.bank_branches (id);
CREATE INDEX IF NOT EXISTS idx_finance_bank_branches_country_id ON finance.bank_branches (country_id);

CREATE TABLE IF NOT EXISTS finance.cost_centers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  legal_entity_id uuid,
  name varchar(200) NOT NULL,
  parent_cost_center_id uuid,
  posting_rules_json jsonb NOT NULL DEFAULT '{}',
  responsible_employee_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_cost_centers_created_at ON finance.cost_centers (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_cost_centers_deleted_at ON finance.cost_centers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_cost_centers_legal_entity_id ON finance.cost_centers (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_finance_cost_centers_parent_cost_center_id ON finance.cost_centers (parent_cost_center_id);
CREATE INDEX IF NOT EXISTS idx_finance_cost_centers_responsible_employee_id ON finance.cost_centers (responsible_employee_id);
CREATE INDEX IF NOT EXISTS idx_finance_cost_centers_tenant ON finance.cost_centers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_cost_centers_tenant_id ON finance.cost_centers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_cost_centers_updated_at ON finance.cost_centers (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_finance_cost_center ON finance.cost_centers (tenant_id, code);

CREATE TABLE IF NOT EXISTS finance.currency_configurations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  currency_id uuid NOT NULL,
  enabled_for_posting boolean NOT NULL DEFAULT false,
  exchange_rate_source varchar(80),
  rounding_mode varchar(24) NOT NULL DEFAULT 'HALF_UP',
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (rounding_mode IN ('HALF_UP', 'HALF_EVEN', 'UP', 'DOWN')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_currency_configurations_created_at ON finance.currency_configurations (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_currency_configurations_deleted_at ON finance.currency_configurations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_currency_configurations_tenant ON finance.currency_configurations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_currency_configurations_tenant_id ON finance.currency_configurations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_currency_configurations_updated_at ON finance.currency_configurations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_finance_currency_configuration ON finance.currency_configurations (tenant_id, currency_id);

CREATE TABLE IF NOT EXISTS finance.dimension_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  dimension_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  external_reference varchar(120),
  legal_entity_id uuid,
  metadata_json jsonb NOT NULL DEFAULT '{}',
  name varchar(200) NOT NULL,
  parent_value_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_dimension_values_created_at ON finance.dimension_values (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_dimension_values_deleted_at ON finance.dimension_values (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_dimension_values_legal_entity_id ON finance.dimension_values (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_finance_dimension_values_parent_value_id ON finance.dimension_values (parent_value_id);
CREATE INDEX IF NOT EXISTS idx_finance_dimension_values_tenant ON finance.dimension_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_dimension_values_tenant_id ON finance.dimension_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_dimension_values_updated_at ON finance.dimension_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_finance_dimension_value ON finance.dimension_values (tenant_id, dimension_id, code);

CREATE TABLE IF NOT EXISTS finance.legal_entity_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  base_currency_id uuid NOT NULL,
  finance_book_id uuid,
  fiscal_calendar_id uuid,
  legal_entity_id uuid NOT NULL,
  posting_status varchar(24) NOT NULL DEFAULT 'DISABLED',
  tax_configuration_json jsonb NOT NULL DEFAULT '{}',
  version bigint NOT NULL DEFAULT 0,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (posting_status IN ('DISABLED', 'ENABLED', 'SUSPENDED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entity_profiles_base_currency_id ON finance.legal_entity_profiles (base_currency_id);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entity_profiles_created_at ON finance.legal_entity_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entity_profiles_deleted_at ON finance.legal_entity_profiles (deleted_at);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entity_profiles_finance_book_id ON finance.legal_entity_profiles (finance_book_id);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entity_profiles_fiscal_calendar_id ON finance.legal_entity_profiles (fiscal_calendar_id);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entity_profiles_tenant ON finance.legal_entity_profiles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entity_profiles_tenant_id ON finance.legal_entity_profiles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_legal_entity_profiles_updated_at ON finance.legal_entity_profiles (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_finance_legal_entity_profile ON finance.legal_entity_profiles (tenant_id, legal_entity_id);

CREATE TABLE IF NOT EXISTS finance.command_audits (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_run_id varchar(36) NOT NULL,
  action text NOT NULL CHECK (action = 'finance.command.queued'),
  actor_id text NOT NULL,
  request_digest char(64) NOT NULL CHECK (request_digest ~ '^[0-9a-f]{64}$'),
  idempotency_key_digest char(64) NOT NULL CHECK (idempotency_key_digest ~ '^[0-9a-f]{64}$'),
  event_id varchar(36) NOT NULL,
  envelope_digest char(64) NOT NULL CHECK (envelope_digest ~ '^[0-9a-f]{64}$'),
  payload_digest char(64) NOT NULL CHECK (payload_digest ~ '^[0-9a-f]{64}$'),
  CONSTRAINT uq_finance_command_audits_command_run_id_tenant_id UNIQUE (tenant_id, command_run_id),
  CONSTRAINT uq_finance_command_audits_event_id_tenant_id UNIQUE (tenant_id, event_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_finance_command_audits_tenant_created ON finance.command_audits (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_finance_command_audits_created_at ON finance.command_audits (created_at);
CREATE INDEX IF NOT EXISTS idx_finance_command_audits_command_run ON finance.command_audits (command_run_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_command_audits_event ON finance.command_audits (event_id);
