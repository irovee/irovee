-- Pilot OSS DDL for tax: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS tax;

CREATE TABLE IF NOT EXISTS tax.categories (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  kind varchar(24) NOT NULL,
  name varchar(200) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (kind IN ('merchandise', 'shipping', 'digital', 'service', 'all')),
  CHECK (status IN ('active', 'inactive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_categories_tenant ON tax.categories (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_categories_id_tenant ON tax.categories (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_category_code ON tax.categories (tenant_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS tax.exemption_certificates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  customer_ref varchar(160) NOT NULL,
  document_id uuid,
  external_reference varchar(160) NOT NULL,
  jurisdiction_ref varchar(80) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active',
  tax_category_ref varchar(80),
  valid_from timestamptz NOT NULL,
  valid_to timestamptz NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'revoked', 'expired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_exemption_certificates_tenant ON tax.exemption_certificates (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_exemption_certificates_id_tenant ON tax.exemption_certificates (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_exemption_reference ON tax.exemption_certificates (tenant_id, external_reference) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS tax.jurisdictions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  country_code char(2) NOT NULL,
  level varchar(24) NOT NULL,
  name varchar(200) NOT NULL,
  parent_ref varchar(80),
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (level IN ('country', 'state', 'province', 'city', 'special')),
  CHECK (status IN ('active', 'inactive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_jurisdictions_tenant ON tax.jurisdictions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_jurisdiction_code ON tax.jurisdictions (tenant_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_jurisdictions_id_tenant ON tax.jurisdictions (id, tenant_id);

CREATE TABLE IF NOT EXISTS tax.policy_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  currency_code char(3) NOT NULL,
  currency_exponent integer NOT NULL DEFAULT 2,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  provider varchar(24) NOT NULL DEFAULT 'local',
  published_at timestamptz,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'draft',
  version_number integer NOT NULL,
  workflow_decision_ref varchar(160),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (provider IN ('local')),
  CHECK (status IN ('draft', 'published', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_policy_versions_tenant ON tax.policy_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_policy_version ON tax.policy_versions (tenant_id, code, version_number) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_policy_versions_id_tenant ON tax.policy_versions (id, tenant_id);

CREATE TABLE IF NOT EXISTS tax.rate_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  component_code varchar(24) NOT NULL,
  customer_type varchar(12) NOT NULL DEFAULT 'all',
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  jurisdiction_ref varchar(80) NOT NULL,
  line_kind varchar(16) NOT NULL DEFAULT 'all',
  policy_version_id uuid NOT NULL,
  priority integer NOT NULL DEFAULT 0,
  rate_basis_points bigint NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'draft',
  tax_category_ref varchar(80) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (customer_type IN ('all', 'b2b', 'b2c')),
  CHECK (line_kind IN ('all', 'merchandise', 'shipping', 'digital')),
  CHECK (status IN ('draft', 'published', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_rate_versions_tenant ON tax.rate_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_rate_versions_id_tenant ON tax.rate_versions (id, tenant_id);

CREATE TABLE IF NOT EXISTS tax.registrations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  jurisdiction_ref varchar(80) NOT NULL,
  registration_number varchar(120) NOT NULL,
  scheme varchar(40) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'suspended', 'closed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_registrations_tenant ON tax.registrations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_registrations_id_tenant ON tax.registrations (id, tenant_id);

CREATE TABLE IF NOT EXISTS tax.subject_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  subject_ref varchar(160) NOT NULL,
  subject_type varchar(16) NOT NULL,
  tax_category_ref varchar(80) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (subject_type IN ('product', 'customer')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_subject_assignments_tenant ON tax.subject_assignments (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_subject_assignments_id_tenant ON tax.subject_assignments (id, tenant_id);

CREATE TABLE IF NOT EXISTS tax.quotes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  input_digest char(64) NOT NULL,
  source_module varchar(80) NOT NULL,
  source_id varchar(160) NOT NULL,
  source_version bigint NOT NULL CHECK (source_version>0),
  policy_version_id uuid NOT NULL,
  currency_code char(3) NOT NULL,
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  prices_include_tax boolean NOT NULL,
  customer_type varchar(12) NOT NULL CHECK (customer_type IN ('b2b','b2c')),
  customer_tax_ref varchar(160),
  exemption_certificate_ref varchar(160),
  origin_jurisdiction_ref varchar(80) NOT NULL,
  destination_jurisdiction_ref varchar(80) NOT NULL,
  taxable_amount_minor bigint NOT NULL CHECK (taxable_amount_minor>=0),
  exempt_amount_minor bigint NOT NULL CHECK (exempt_amount_minor>=0),
  tax_amount_minor bigint NOT NULL CHECK (tax_amount_minor>=0),
  total_amount_minor bigint NOT NULL CHECK (total_amount_minor>=0),
  expires_at timestamptz NOT NULL,
  decision_digest char(64) NOT NULL,
  status varchar(20) NOT NULL CHECK (status IN ('quoted','committed','reversed','expired')),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_quotes_idempotency ON tax.quotes (tenant_id, idempotency_key);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_quotes_source_version ON tax.quotes (tenant_id, source_module, source_id, source_version, input_digest);
CREATE INDEX IF NOT EXISTS idx_tax_quotes_expiry ON tax.quotes (tenant_id, status, expires_at);
CREATE INDEX IF NOT EXISTS idx_tax_quotes_policy ON tax.quotes (tenant_id, policy_version_id, created_at);

CREATE TABLE IF NOT EXISTS tax.quote_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  quote_id uuid NOT NULL,
  source_line_id uuid NOT NULL,
  product_ref varchar(160),
  tax_category_ref varchar(80) NOT NULL,
  line_kind varchar(16) NOT NULL CHECK (line_kind IN ('merchandise','shipping','digital')),
  gross_amount_minor bigint NOT NULL CHECK (gross_amount_minor>=0),
  discount_amount_minor bigint NOT NULL CHECK (discount_amount_minor BETWEEN 0 AND gross_amount_minor),
  taxable_amount_minor bigint NOT NULL CHECK (taxable_amount_minor>=0),
  exempt_amount_minor bigint NOT NULL CHECK (exempt_amount_minor>=0),
  tax_amount_minor bigint NOT NULL CHECK (tax_amount_minor>=0),
  created_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_quote_lines_source ON tax.quote_lines (tenant_id, quote_id, source_line_id);
CREATE INDEX IF NOT EXISTS idx_tax_quote_lines_quote ON tax.quote_lines (tenant_id, quote_id, id);

CREATE TABLE IF NOT EXISTS tax.quote_components (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  quote_line_id uuid NOT NULL,
  code varchar(24) NOT NULL,
  jurisdiction_ref varchar(80) NOT NULL,
  rate_basis_points bigint NOT NULL CHECK (rate_basis_points>=0),
  amount_minor bigint NOT NULL CHECK (amount_minor>=0),
  created_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_quote_components_line ON tax.quote_components (tenant_id, quote_line_id, id);

CREATE TABLE IF NOT EXISTS tax.transactions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  quote_id uuid NOT NULL,
  source_module varchar(80) NOT NULL,
  source_id varchar(160) NOT NULL,
  source_version bigint NOT NULL CHECK (source_version>0),
  decision_digest char(64) NOT NULL,
  status varchar(20) NOT NULL CHECK (status IN ('committed','reversed')),
  committed_at timestamptz NOT NULL,
  reversed_at timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  recovery_status text NOT NULL DEFAULT 'none' CHECK (recovery_status IN('none','confirm_commit','confirm_reversal','defer','reversal_confirmed')),
  recovery_command_id uuid,
  recovery_reason text,
  recovery_source_evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(recovery_source_evidence_refs)='array'),
  recovery_request_digest char(64),
  recovery_result_digest char(64),
  recovery_event_id uuid,
  recovery_audit_event_id uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_transactions_quote ON tax.transactions (tenant_id, quote_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_transactions_source ON tax.transactions (tenant_id, source_module, source_id, source_version);
CREATE INDEX IF NOT EXISTS idx_tax_transactions_status ON tax.transactions (tenant_id, status, committed_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_tax_transaction_recovery_command ON tax.transactions (tenant_id, recovery_command_id) WHERE recovery_command_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS tax.reversals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  transaction_id uuid NOT NULL,
  source_module varchar(80) NOT NULL,
  source_id varchar(160) NOT NULL,
  source_version bigint NOT NULL CHECK (source_version>0),
  reason_code varchar(80) NOT NULL,
  reversed_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_reversals_transaction ON tax.reversals (tenant_id, transaction_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_reversals_command ON tax.reversals (tenant_id, command_id);

CREATE TABLE IF NOT EXISTS tax.reconciliation_cases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  operation_type varchar(40) NOT NULL,
  source_event_id uuid NOT NULL,
  source_id varchar(160) NOT NULL,
  failed_step varchar(80) NOT NULL,
  reason_code varchar(80) NOT NULL,
  attempt_count integer NOT NULL CHECK (attempt_count>0),
  status varchar(20) NOT NULL CHECK (status IN ('open','resolved')),
  resolved_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_reconciliation_source ON tax.reconciliation_cases (tenant_id, source_event_id, operation_type);
CREATE INDEX IF NOT EXISTS idx_tax_reconciliation_open ON tax.reconciliation_cases (tenant_id, status, created_at);

CREATE TABLE IF NOT EXISTS tax.decision_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  event_type varchar(160) NOT NULL,
  event_version integer NOT NULL CHECK (event_version>0),
  aggregate_id varchar(160) NOT NULL,
  payload jsonb NOT NULL CHECK (jsonb_typeof(payload)='object'),
  content_sha256 char(64) NOT NULL,
  occurred_at timestamptz NOT NULL,
  actor_id uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_decision_events_id_tenant ON tax.decision_events (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_tax_decision_events_aggregate ON tax.decision_events (tenant_id, aggregate_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_tax_decision_events_type ON tax.decision_events (tenant_id, event_type, occurred_at);

CREATE TABLE IF NOT EXISTS tax.compliance_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  provider varchar(40) NOT NULL CHECK (provider='cleartax'),
  base_url varchar(500) NOT NULL,
  gstin varchar(15) NOT NULL,
  auth_token_ref varchar(500) NOT NULL,
  branch varchar(120),
  status varchar(40) NOT NULL CHECK (status IN ('active','disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_compliance_accounts_code ON tax.compliance_accounts (tenant_id, code);

CREATE TABLE IF NOT EXISTS tax.compliance_submissions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  payload_hash char(64) NOT NULL,
  provider_account_code varchar(80) NOT NULL,
  provider varchar(40) NOT NULL CHECK (provider='cleartax'),
  status varchar(40) NOT NULL CHECK (status IN ('pending','succeeded','failed','unknown')),
  irn varchar(64),
  ack_no bigint,
  ack_dt varchar(40),
  document_status varchar(40),
  errors jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(errors)='array'),
  last_error varchar(500),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tax_compliance_submissions_key ON tax.compliance_submissions (tenant_id, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_tax_compliance_pending ON tax.compliance_submissions (tenant_id, status, updated_at);
