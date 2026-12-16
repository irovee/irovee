-- Pilot OSS DDL for expense: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS expense;

CREATE TABLE IF NOT EXISTS expense.expense_claims (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_expense_claims_code ON expense.expense_claims (code);
CREATE INDEX IF NOT EXISTS idx_expense_expense_claims_created_at ON expense.expense_claims (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_expense_claims_deleted_at ON expense.expense_claims (deleted_at);
CREATE INDEX IF NOT EXISTS idx_expense_expense_claims_status ON expense.expense_claims (status);
CREATE INDEX IF NOT EXISTS idx_expense_expense_claims_tenant ON expense.expense_claims (tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_expense_claims_tenant_id ON expense.expense_claims (tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_expense_claims_updated_at ON expense.expense_claims (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_expense_expense_claims_tenant_id ON expense.expense_claims (id, tenant_id);

CREATE TABLE IF NOT EXISTS expense.expense_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_expense_lines_code ON expense.expense_lines (code);
CREATE INDEX IF NOT EXISTS idx_expense_expense_lines_created_at ON expense.expense_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_expense_lines_deleted_at ON expense.expense_lines (deleted_at);
CREATE INDEX IF NOT EXISTS idx_expense_expense_lines_status ON expense.expense_lines (status);
CREATE INDEX IF NOT EXISTS idx_expense_expense_lines_tenant ON expense.expense_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_expense_lines_tenant_id ON expense.expense_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_expense_lines_updated_at ON expense.expense_lines (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_expense_expense_lines_tenant_id ON expense.expense_lines (id, tenant_id);

CREATE TABLE IF NOT EXISTS expense.reimbursements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursements_code ON expense.reimbursements (code);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursements_created_at ON expense.reimbursements (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursements_deleted_at ON expense.reimbursements (deleted_at);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursements_status ON expense.reimbursements (status);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursements_tenant ON expense.reimbursements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursements_tenant_id ON expense.reimbursements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursements_updated_at ON expense.reimbursements (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_expense_reimbursements_tenant_id ON expense.reimbursements (id, tenant_id);

CREATE TABLE IF NOT EXISTS expense.policy_sets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  policy_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  current_version_id uuid,
  status varchar(32) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','active','retired')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_policy_sets_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_policy_sets_policy_key_tenant_id UNIQUE (tenant_id, policy_key),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_policy_sets_tenant_status ON expense.policy_sets (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_expense_policy_sets_current_version ON expense.policy_sets (tenant_id, current_version_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_sets_created_at ON expense.policy_sets (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_policy_sets_updated_at ON expense.policy_sets (updated_at);

CREATE TABLE IF NOT EXISTS expense.policy_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  policy_set_id uuid NOT NULL,
  version_number integer NOT NULL CHECK (version_number > 0),
  effective_from date NOT NULL,
  effective_to date,
  currency_code char(3) NOT NULL,
  checksum varchar(128) NOT NULL,
  workflow_ref varchar(160),
  published_at timestamptz,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_policy_versions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_policy_versions_policy_set_id_tenant_id_version_number UNIQUE (tenant_id, policy_set_id, version_number),
  CONSTRAINT uq_expense_policy_versions_checksum_tenant_id UNIQUE (tenant_id, checksum),
  CONSTRAINT uq_expense_policy_versions_tenant_id UNIQUE (tenant_id, id),
  CHECK (effective_to IS NULL OR effective_to >= effective_from),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_policy_versions_set ON expense.policy_versions (tenant_id, policy_set_id, effective_from);
CREATE INDEX IF NOT EXISTS idx_expense_policy_versions_created_at ON expense.policy_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_policy_versions_policy_set_id_fk ON expense.policy_versions (policy_set_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_versions_tenant_purge ON expense.policy_versions (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.policy_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  policy_version_id uuid NOT NULL,
  rule_key varchar(120) NOT NULL,
  rule_type varchar(48) NOT NULL,
  expense_category_ref varchar(160),
  configuration_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  priority integer NOT NULL DEFAULT 0,
  blocking boolean NOT NULL DEFAULT TRUE,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_policy_rules_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_policy_rules_policy_version_id_rule_key_tenant_id UNIQUE (tenant_id, policy_version_id, rule_key),
  CONSTRAINT uq_expense_policy_rules_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_policy_rules_version ON expense.policy_rules (tenant_id, policy_version_id, priority);
CREATE INDEX IF NOT EXISTS idx_expense_policy_rules_created_at ON expense.policy_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_policy_rules_policy_version_id_fk ON expense.policy_rules (policy_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_rules_tenant_purge ON expense.policy_rules (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.onboarding_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  source_document_ref varchar(160) NOT NULL,
  source_checksum varchar(128) NOT NULL,
  ai_release_ref varchar(160),
  input_mapping_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  accepted_count integer NOT NULL DEFAULT 0 CHECK (accepted_count >= 0),
  rejected_count integer NOT NULL DEFAULT 0 CHECK (rejected_count >= 0),
  completion_digest varchar(128),
  completed_at timestamptz,
  status varchar(32) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','processing','review','completed','failed')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_onboarding_runs_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_onboarding_runs_source_checksum_tenant_id UNIQUE (tenant_id, source_checksum),
  CONSTRAINT uq_expense_onboarding_runs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_onboarding_runs_tenant_status ON expense.onboarding_runs (tenant_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_expense_onboarding_runs_created_at ON expense.onboarding_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_onboarding_runs_updated_at ON expense.onboarding_runs (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_onboarding_runs_tenant_purge ON expense.onboarding_runs (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.onboarding_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  onboarding_run_id uuid NOT NULL,
  source_locator varchar(255) NOT NULL,
  target_type varchar(64) NOT NULL,
  proposed_value_json jsonb NOT NULL,
  approved_value_json jsonb,
  confidence numeric(7,6) CHECK (confidence BETWEEN 0 AND 1),
  issue_codes_json jsonb NOT NULL DEFAULT '[]'::jsonb,
  review_decision varchar(24),
  reviewed_by_ref varchar(160),
  reviewed_at timestamptz,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_onboarding_items_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_onboarding_items_onboarding_run_id_source_locator_target_type_tenant_id UNIQUE (tenant_id, onboarding_run_id, source_locator, target_type),
  CONSTRAINT uq_expense_onboarding_items_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_onboarding_items_run ON expense.onboarding_items (tenant_id, onboarding_run_id, review_decision);
CREATE INDEX IF NOT EXISTS idx_expense_onboarding_items_created_at ON expense.onboarding_items (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_onboarding_items_onboarding_run_id_fk ON expense.onboarding_items (onboarding_run_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_onboarding_items_tenant_purge ON expense.onboarding_items (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.claimant_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  claimant_ref varchar(160) NOT NULL,
  employment_version_ref varchar(160) NOT NULL,
  manager_ref varchar(160),
  legal_entity_ref varchar(160) NOT NULL,
  cost_center_ref varchar(160),
  default_currency_code char(3) NOT NULL,
  snapshot_json jsonb NOT NULL,
  snapshot_hash varchar(128) NOT NULL,
  captured_at timestamptz NOT NULL,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_claimant_snapshots_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_claimant_snapshots_claimant_ref_employment_version_ref_snapshot_hash_tenant_id UNIQUE (tenant_id, claimant_ref, employment_version_ref, snapshot_hash),
  CONSTRAINT uq_expense_claimant_snapshots_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_claimant_snapshots_claimant ON expense.claimant_snapshots (tenant_id, claimant_ref, captured_at);
CREATE INDEX IF NOT EXISTS idx_expense_claimant_snapshots_created_at ON expense.claimant_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_claimant_snapshots_tenant_purge ON expense.claimant_snapshots (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.reports (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  report_number varchar(80) NOT NULL,
  claimant_snapshot_id uuid NOT NULL,
  policy_version_id uuid NOT NULL,
  purpose text NOT NULL,
  currency_code char(3) NOT NULL,
  period_start date NOT NULL,
  period_end date NOT NULL,
  claimed_amount numeric(20,6) NOT NULL DEFAULT 0 CHECK (claimed_amount >= 0),
  approved_amount numeric(20,6) CHECK (approved_amount >= 0),
  submission_digest varchar(128),
  workflow_ref varchar(160),
  submitted_at timestamptz,
  status varchar(32) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','submitted','in_review','approved','rejected','withdrawn','reimbursing','settled','cancelled')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_reports_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_reports_report_number_tenant_id UNIQUE (tenant_id, report_number),
  CONSTRAINT uq_expense_reports_tenant_id UNIQUE (tenant_id, id),
  CHECK (period_end >= period_start),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_reports_claimant_status ON expense.reports (tenant_id, claimant_snapshot_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_expense_reports_policy ON expense.reports (tenant_id, policy_version_id);
CREATE INDEX IF NOT EXISTS idx_expense_reports_created_at ON expense.reports (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_reports_updated_at ON expense.reports (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_reports_claimant_snapshot_id_fk ON expense.reports (claimant_snapshot_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_reports_policy_version_id_fk ON expense.reports (policy_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_reports_tenant_purge ON expense.reports (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.report_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  report_id uuid NOT NULL,
  line_number integer NOT NULL CHECK (line_number > 0),
  expense_category_ref varchar(160) NOT NULL,
  transaction_date date NOT NULL,
  merchant_name varchar(300),
  description text NOT NULL,
  original_amount numeric(20,6) NOT NULL CHECK (original_amount >= 0),
  original_currency_code char(3) NOT NULL,
  report_amount numeric(20,6) NOT NULL CHECK (report_amount >= 0),
  exchange_rate_ref varchar(160),
  line_digest varchar(128) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','submitted','approved','rejected','cancelled')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_report_lines_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_report_lines_line_number_report_id_tenant_id UNIQUE (tenant_id, report_id, line_number),
  CONSTRAINT uq_expense_report_lines_line_digest_tenant_id UNIQUE (tenant_id, line_digest),
  CONSTRAINT uq_expense_report_lines_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_report_lines_report ON expense.report_lines (tenant_id, report_id, line_number);
CREATE INDEX IF NOT EXISTS idx_expense_report_lines_created_at ON expense.report_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_report_lines_updated_at ON expense.report_lines (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_report_lines_report_id_fk ON expense.report_lines (report_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_report_lines_tenant_purge ON expense.report_lines (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  report_line_id uuid NOT NULL,
  allocation_number integer NOT NULL CHECK (allocation_number > 0),
  dimension_type varchar(48) NOT NULL,
  dimension_ref varchar(160) NOT NULL,
  percentage numeric(9,6) CHECK (percentage BETWEEN 0 AND 100),
  amount numeric(20,6) NOT NULL CHECK (amount >= 0),
  currency_code char(3) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active','replaced','cancelled')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_allocations_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_allocations_allocation_number_report_line_id_tenant_id UNIQUE (tenant_id, report_line_id, allocation_number),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_allocations_line ON expense.allocations (tenant_id, report_line_id);
CREATE INDEX IF NOT EXISTS idx_expense_allocations_created_at ON expense.allocations (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_allocations_updated_at ON expense.allocations (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_allocations_report_line_id_fk ON expense.allocations (report_line_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_allocations_tenant_purge ON expense.allocations (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.receipt_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  report_line_id uuid NOT NULL,
  document_version_ref varchar(160) NOT NULL,
  document_checksum varchar(128) NOT NULL,
  receipt_date date,
  receipt_amount numeric(20,6) CHECK (receipt_amount >= 0),
  currency_code char(3),
  verification_status varchar(24) NOT NULL DEFAULT 'pending' CHECK (verification_status IN ('pending','confirmed','rejected','quarantined')),
  confirmed_by_ref varchar(160),
  confirmed_at timestamptz,
  status varchar(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active','replaced','removed')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_receipt_refs_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_receipt_refs_document_checksum_report_line_id_tenant_id UNIQUE (tenant_id, report_line_id, document_checksum),
  CONSTRAINT uq_expense_receipt_refs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_refs_line ON expense.receipt_refs (tenant_id, report_line_id, verification_status);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_refs_created_at ON expense.receipt_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_refs_updated_at ON expense.receipt_refs (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_refs_report_line_id_fk ON expense.receipt_refs (report_line_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_refs_tenant_purge ON expense.receipt_refs (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.receipt_extractions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  receipt_ref_id uuid NOT NULL,
  ai_run_ref varchar(160) NOT NULL,
  model_release_ref varchar(160) NOT NULL,
  prompt_version_ref varchar(160),
  extracted_fields_json jsonb NOT NULL,
  confidence_json jsonb NOT NULL,
  result_hash varchar(128) NOT NULL,
  confirmed_fields_json jsonb,
  reviewed_by_ref varchar(160),
  reviewed_at timestamptz,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_receipt_extractions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_receipt_extractions_ai_run_ref_receipt_ref_id_result_hash_tenant_id UNIQUE (tenant_id, receipt_ref_id, ai_run_ref, result_hash),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_extractions_receipt ON expense.receipt_extractions (tenant_id, receipt_ref_id);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_extractions_created_at ON expense.receipt_extractions (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_extractions_receipt_ref_id_fk ON expense.receipt_extractions (receipt_ref_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_receipt_extractions_tenant_purge ON expense.receipt_extractions (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.allowance_claims (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  report_line_id uuid NOT NULL,
  allowance_type varchar(24) NOT NULL CHECK (allowance_type IN ('mileage','per_diem')),
  rate_ref varchar(160) NOT NULL,
  quantity numeric(20,6) NOT NULL CHECK (quantity > 0),
  unit_code varchar(32) NOT NULL,
  rate_amount numeric(20,8) NOT NULL CHECK (rate_amount >= 0),
  currency_code char(3) NOT NULL,
  reduction_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  calculated_amount numeric(20,6) NOT NULL CHECK (calculated_amount >= 0),
  calculation_digest varchar(128) NOT NULL,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_allowance_claims_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_allowance_claims_report_line_id_tenant_id UNIQUE (tenant_id, report_line_id),
  CONSTRAINT uq_expense_allowance_claims_calculation_digest_tenant_id UNIQUE (tenant_id, calculation_digest),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_allowance_claims_line ON expense.allowance_claims (tenant_id, report_line_id);
CREATE INDEX IF NOT EXISTS idx_expense_allowance_claims_created_at ON expense.allowance_claims (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_allowance_claims_report_line_id_fk ON expense.allowance_claims (report_line_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_allowance_claims_tenant_purge ON expense.allowance_claims (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.cash_advances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  advance_number varchar(80) NOT NULL,
  claimant_ref varchar(160) NOT NULL,
  policy_version_id uuid NOT NULL,
  requested_amount numeric(20,6) NOT NULL CHECK (requested_amount > 0),
  approved_amount numeric(20,6) CHECK (approved_amount >= 0),
  currency_code char(3) NOT NULL,
  workflow_ref varchar(160),
  payment_instruction_ref varchar(160),
  due_at timestamptz,
  status varchar(32) NOT NULL DEFAULT 'requested' CHECK (status IN ('requested','approved','rejected','paying','paid','partially_settled','settled','overdue','cancelled')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_cash_advances_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_cash_advances_advance_number_tenant_id UNIQUE (tenant_id, advance_number),
  CONSTRAINT uq_expense_cash_advances_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_cash_advances_claimant_due ON expense.cash_advances (tenant_id, claimant_ref, status, due_at);
CREATE INDEX IF NOT EXISTS idx_expense_cash_advances_policy ON expense.cash_advances (tenant_id, policy_version_id);
CREATE INDEX IF NOT EXISTS idx_expense_cash_advances_created_at ON expense.cash_advances (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_cash_advances_updated_at ON expense.cash_advances (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_cash_advances_policy_version_id_fk ON expense.cash_advances (policy_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_cash_advances_tenant_purge ON expense.cash_advances (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.advance_settlements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  cash_advance_id uuid NOT NULL,
  expense_report_id uuid,
  applied_amount numeric(20,6) NOT NULL DEFAULT 0 CHECK (applied_amount >= 0),
  returned_amount numeric(20,6) NOT NULL DEFAULT 0 CHECK (returned_amount >= 0),
  outstanding_amount numeric(20,6) NOT NULL CHECK (outstanding_amount >= 0),
  settlement_ref varchar(160),
  settled_at timestamptz NOT NULL,
  settlement_digest varchar(128) NOT NULL,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_advance_settlements_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_advance_settlements_settlement_digest_tenant_id UNIQUE (tenant_id, settlement_digest),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_advance_settlements_advance ON expense.advance_settlements (tenant_id, cash_advance_id, settled_at);
CREATE INDEX IF NOT EXISTS idx_expense_advance_settlements_report ON expense.advance_settlements (tenant_id, expense_report_id);
CREATE INDEX IF NOT EXISTS idx_expense_advance_settlements_created_at ON expense.advance_settlements (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_advance_settlements_cash_advance_id_fk ON expense.advance_settlements (cash_advance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_advance_settlements_expense_report_id_fk ON expense.advance_settlements (expense_report_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_advance_settlements_tenant_purge ON expense.advance_settlements (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.card_transactions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  card_account_ref varchar(160) NOT NULL,
  provider_transaction_ref varchar(255) NOT NULL,
  transaction_type varchar(24) NOT NULL CHECK (transaction_type IN ('purchase','refund','fee','adjustment')),
  transaction_at timestamptz NOT NULL,
  posted_at timestamptz,
  merchant_name varchar(300),
  merchant_category_code varchar(20),
  amount numeric(20,6) NOT NULL,
  currency_code char(3) NOT NULL,
  payload_digest varchar(128) NOT NULL,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_card_transactions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_card_transactions_provider_transaction_ref_tenant_id UNIQUE (tenant_id, provider_transaction_ref),
  CONSTRAINT uq_expense_card_transactions_payload_digest_tenant_id UNIQUE (tenant_id, payload_digest),
  CONSTRAINT uq_expense_card_transactions_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_card_transactions_account_time ON expense.card_transactions (tenant_id, card_account_ref, transaction_at);
CREATE INDEX IF NOT EXISTS idx_expense_card_transactions_created_at ON expense.card_transactions (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_card_transactions_tenant_purge ON expense.card_transactions (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.card_matches (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  card_transaction_id uuid NOT NULL,
  report_line_id uuid NOT NULL,
  match_type varchar(24) NOT NULL,
  match_score numeric(7,6) CHECK (match_score BETWEEN 0 AND 1),
  reason_code varchar(80) NOT NULL,
  matched_by_ref varchar(160) NOT NULL,
  matched_at timestamptz NOT NULL,
  unmatched_at timestamptz,
  status varchar(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active','unmatched','personal')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_card_matches_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_expense_card_matches_active_transaction ON expense.card_matches (tenant_id, card_transaction_id) WHERE status = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS uniq_expense_card_matches_active_line ON expense.card_matches (tenant_id, report_line_id) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_expense_card_matches_transaction ON expense.card_matches (tenant_id, card_transaction_id, status);
CREATE INDEX IF NOT EXISTS idx_expense_card_matches_line ON expense.card_matches (tenant_id, report_line_id, status);
CREATE INDEX IF NOT EXISTS idx_expense_card_matches_created_at ON expense.card_matches (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_card_matches_updated_at ON expense.card_matches (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_card_matches_card_transaction_id_fk ON expense.card_matches (card_transaction_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_card_matches_report_line_id_fk ON expense.card_matches (report_line_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_card_matches_tenant_purge ON expense.card_matches (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.policy_evaluations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  report_id uuid NOT NULL,
  policy_version_id uuid NOT NULL,
  input_digest varchar(128) NOT NULL,
  decision varchar(24) NOT NULL CHECK (decision IN ('pass','review','fail')),
  evaluated_at timestamptz NOT NULL,
  result_digest varchar(128) NOT NULL,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_policy_evaluations_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_policy_evaluations_input_digest_policy_version_id_report_id_tenant_id UNIQUE (tenant_id, report_id, policy_version_id, input_digest),
  CONSTRAINT uq_expense_policy_evaluations_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_policy_evaluations_report ON expense.policy_evaluations (tenant_id, report_id, evaluated_at);
CREATE INDEX IF NOT EXISTS idx_expense_policy_evaluations_policy ON expense.policy_evaluations (tenant_id, policy_version_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_evaluations_created_at ON expense.policy_evaluations (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_policy_evaluations_report_id_fk ON expense.policy_evaluations (report_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_evaluations_policy_version_id_fk ON expense.policy_evaluations (policy_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_evaluations_tenant_purge ON expense.policy_evaluations (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.policy_findings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  policy_evaluation_id uuid NOT NULL,
  report_line_id uuid,
  finding_code varchar(80) NOT NULL,
  severity varchar(24) NOT NULL,
  blocking boolean NOT NULL,
  observed_value_json jsonb,
  limit_value_json jsonb,
  resolved_by_exception_id uuid,
  status varchar(32) NOT NULL DEFAULT 'open' CHECK (status IN ('open','waived','resolved')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_policy_findings_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_policy_findings_finding_code_policy_evaluation_id_report_line_id_tenant_id UNIQUE (tenant_id, policy_evaluation_id, report_line_id, finding_code),
  CONSTRAINT uq_expense_policy_findings_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_policy_findings_evaluation ON expense.policy_findings (tenant_id, policy_evaluation_id, status);
CREATE INDEX IF NOT EXISTS idx_expense_policy_findings_line ON expense.policy_findings (tenant_id, report_line_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_findings_created_at ON expense.policy_findings (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_policy_findings_updated_at ON expense.policy_findings (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_policy_findings_policy_evaluation_id_fk ON expense.policy_findings (policy_evaluation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_findings_report_line_id_fk ON expense.policy_findings (report_line_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_policy_findings_tenant_purge ON expense.policy_findings (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.exception_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  report_id uuid NOT NULL,
  finding_id uuid NOT NULL,
  reason text NOT NULL,
  workflow_ref varchar(160) NOT NULL,
  decision varchar(24),
  decided_by_ref varchar(160),
  decided_at timestamptz,
  decision_reason text,
  status varchar(32) NOT NULL DEFAULT 'requested' CHECK (status IN ('requested','approved','rejected','cancelled')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_exception_requests_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_exception_requests_finding_id_tenant_id_workflow_ref UNIQUE (tenant_id, finding_id, workflow_ref),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_exception_requests_report ON expense.exception_requests (tenant_id, report_id, status);
CREATE INDEX IF NOT EXISTS idx_expense_exception_requests_finding ON expense.exception_requests (tenant_id, finding_id);
CREATE INDEX IF NOT EXISTS idx_expense_exception_requests_created_at ON expense.exception_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_exception_requests_updated_at ON expense.exception_requests (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_exception_requests_report_id_fk ON expense.exception_requests (report_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_exception_requests_finding_id_fk ON expense.exception_requests (finding_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_exception_requests_tenant_purge ON expense.exception_requests (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.reimbursement_instructions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  report_id uuid NOT NULL,
  report_version bigint NOT NULL CHECK (report_version > 0),
  payee_ref varchar(160) NOT NULL,
  payment_profile_ref varchar(160) NOT NULL,
  route_type varchar(24) NOT NULL,
  amount numeric(20,6) NOT NULL CHECK (amount > 0),
  currency_code char(3) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  external_instruction_ref varchar(160),
  status varchar(32) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','unknown','settled','failed','cancelled','returned')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_reimbursement_instructions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_reimbursement_instructions_report_id_report_version_tenant_id UNIQUE (tenant_id, report_id, report_version),
  CONSTRAINT uq_expense_reimbursement_instructions_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_expense_reimbursement_instructions_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_instructions_report ON expense.reimbursement_instructions (tenant_id, report_id, status);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_instructions_created_at ON expense.reimbursement_instructions (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_instructions_updated_at ON expense.reimbursement_instructions (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_instructions_report_id_fk ON expense.reimbursement_instructions (report_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_instructions_tenant_purge ON expense.reimbursement_instructions (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.reimbursement_observations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  reimbursement_instruction_id uuid NOT NULL,
  owner_event_ref varchar(160) NOT NULL,
  outcome varchar(32) NOT NULL CHECK (outcome IN ('accepted','unknown','partial','settled','failed','cancelled','returned')),
  amount numeric(20,6) CHECK (amount >= 0),
  currency_code char(3),
  owner_reference varchar(160),
  observed_at timestamptz NOT NULL,
  payload_digest varchar(128) NOT NULL,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_reimbursement_observations_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_reimbursement_observations_owner_event_ref_tenant_id UNIQUE (tenant_id, owner_event_ref),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_observations_instruction ON expense.reimbursement_observations (tenant_id, reimbursement_instruction_id, observed_at);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_observations_created_at ON expense.reimbursement_observations (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_observations_reimbursement_instruction_id_fk ON expense.reimbursement_observations (reimbursement_instruction_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_reimbursement_observations_tenant_purge ON expense.reimbursement_observations (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.accounting_exports (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  export_number varchar(80) NOT NULL,
  source_type varchar(32) NOT NULL,
  source_id uuid NOT NULL,
  source_version bigint NOT NULL CHECK (source_version > 0),
  currency_code char(3) NOT NULL,
  debit_total numeric(20,6) NOT NULL CHECK (debit_total >= 0),
  credit_total numeric(20,6) NOT NULL CHECK (credit_total >= 0),
  export_digest varchar(128) NOT NULL,
  accounting_document_ref varchar(160),
  published_at timestamptz,
  status varchar(32) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published','acknowledged','rejected','reversed')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_accounting_exports_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_accounting_exports_export_number_tenant_id UNIQUE (tenant_id, export_number),
  CONSTRAINT uq_expense_accounting_exports_source_id_source_type_source_version_tenant_id UNIQUE (tenant_id, source_type, source_id, source_version),
  CONSTRAINT uq_expense_accounting_exports_export_digest_tenant_id UNIQUE (tenant_id, export_digest),
  CONSTRAINT uq_expense_accounting_exports_tenant_id UNIQUE (tenant_id, id),
  CHECK (debit_total = credit_total),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_exports_status ON expense.accounting_exports (tenant_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_exports_created_at ON expense.accounting_exports (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_exports_updated_at ON expense.accounting_exports (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_exports_tenant_purge ON expense.accounting_exports (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.accounting_export_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  accounting_export_id uuid NOT NULL,
  line_number integer NOT NULL CHECK (line_number > 0),
  account_ref varchar(160) NOT NULL,
  dimension_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  debit_amount numeric(20,6) NOT NULL DEFAULT 0 CHECK (debit_amount >= 0),
  credit_amount numeric(20,6) NOT NULL DEFAULT 0 CHECK (credit_amount >= 0),
  tax_determination_ref varchar(160),
  source_line_id uuid,
  line_digest varchar(128) NOT NULL,
  created_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_accounting_export_lines_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_accounting_export_lines_accounting_export_id_line_number_tenant_id UNIQUE (tenant_id, accounting_export_id, line_number),
  CHECK ((debit_amount > 0 AND credit_amount = 0) OR (credit_amount > 0 AND debit_amount = 0)),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_export_lines_export ON expense.accounting_export_lines (tenant_id, accounting_export_id, line_number);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_export_lines_source ON expense.accounting_export_lines (tenant_id, source_line_id);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_export_lines_created_at ON expense.accounting_export_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_export_lines_accounting_export_id_fk ON expense.accounting_export_lines (accounting_export_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_export_lines_source_line_id_fk ON expense.accounting_export_lines (source_line_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_expense_accounting_export_lines_tenant_purge ON expense.accounting_export_lines (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.reconciliation_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  reconciliation_key varchar(160) NOT NULL,
  subject_type varchar(48) NOT NULL,
  subject_id uuid NOT NULL,
  expected_digest varchar(128) NOT NULL,
  observed_digest varchar(128),
  difference_code varchar(80),
  resolution_status varchar(24) NOT NULL DEFAULT 'open' CHECK (resolution_status IN ('open','matched','accepted_difference','reprocessed','failed')),
  resolved_by_ref varchar(160),
  resolved_at timestamptz,
  evidence_ref varchar(160),
  status varchar(32) NOT NULL DEFAULT 'open' CHECK (status IN ('open','resolved','failed')),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  CONSTRAINT uq_expense_reconciliation_items_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_expense_reconciliation_items_reconciliation_key_tenant_id UNIQUE (tenant_id, reconciliation_key),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_expense_reconciliation_open ON expense.reconciliation_items (tenant_id, resolution_status, created_at);
CREATE INDEX IF NOT EXISTS idx_expense_reconciliation_items_created_at ON expense.reconciliation_items (created_at);
CREATE INDEX IF NOT EXISTS idx_expense_reconciliation_items_updated_at ON expense.reconciliation_items (updated_at);
CREATE INDEX IF NOT EXISTS idx_expense_reconciliation_items_tenant_purge ON expense.reconciliation_items (tenant_id, id);

CREATE TABLE IF NOT EXISTS expense.erp_partner_capability_installations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  activated_at timestamptz,
  capabilities jsonb NOT NULL DEFAULT '[]',
  idempotency_key varchar(180) NOT NULL,
  limits jsonb NOT NULL DEFAULT '{}',
  offer_version_ref uuid NOT NULL,
  partner_ref varchar(160) NOT NULL,
  revision_id uuid,
  snapshot_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  subscription_id uuid NOT NULL,
  supersedes_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'superseded', 'suspended')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_erp_partner_capability_installations_tenant ON expense.erp_partner_capability_installations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_erp_partner_capability_installation ON expense.erp_partner_capability_installations (tenant_id, idempotency_key) WHERE deleted_at IS NULL;
